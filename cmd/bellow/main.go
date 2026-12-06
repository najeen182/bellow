// Command bellow watches Docker for compose deployments and tells you how
// they went, on Slack or by email.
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
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: bellow <command> [flags]

commands:
  run      watch Docker and send deployment updates
  test     send a sample update to every notifier and exit
  version  print the version

flags for run and test:
  -config path  config file (default bellow.yml, or set BELLOW_CONFIG)

flags for run:
  -dry-run      log updates instead of sending them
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
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := loadConfig(flags, *configPath)
	if err != nil {
		return err
	}
	routes, err := buildRoutes(cfg)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if name == "test" {
		return sendTest(ctx, cfg, routes)
	}
	return watch(ctx, cfg, routes, *dryRun)
}
