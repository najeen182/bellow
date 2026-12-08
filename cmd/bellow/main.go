// Command bellow watches Docker for compose deployments and tells you how
// they went, on Slack, by email or to a webhook.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // so TZ works in the distroless image, which has no zoneinfo

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/domain"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: bellow <command> [flags]

commands:
  run      watch Docker and send deployment updates
  test     send a sample update and exit
  version  print the version

flags for run and test:
  -config path    config file (default bellow.yml, or set BELLOW_CONFIG)

flags for run:
  -dry-run        log updates instead of sending them

flags for test:
  -slack channel  Slack channel(s) to send to, comma-separated
  -email address  address(es) to send to, comma-separated
  -webhook name   webhook(s) from the config to send to, comma-separated
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "bellow:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("missing command")
	}
	switch args[0] {
	case "run", "test":
		return command(args[0], args[1:])
	case "version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q, see bellow help", args[0])
	}
}

func command(name string, args []string) error {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	configPath := flags.String(configFlag, config.DefaultConfigFile, "config file")
	dryRun := flags.Bool("dry-run", false, "log updates instead of sending them")
	slack := flags.String(domain.ChannelSlack, "", "slack channels for test")
	email := flags.String(domain.ChannelEmail, "", "email addresses for test")
	webhook := flags.String(domain.ChannelWebhook, "", "webhook names for test")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := loadConfig(flags, *configPath)
	if err != nil {
		return err
	}
	notifiers, err := buildNotifiers(cfg)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if name == "test" {
		targets := map[string]string{domain.ChannelSlack: *slack, domain.ChannelEmail: *email, domain.ChannelWebhook: *webhook}
		return sendTest(ctx, cfg, notifiers, targets)
	}
	return watch(ctx, cfg, notifiers, *dryRun)
}
