package main

import (
	"context"
	"flag"
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/notify"
)

type recorder struct{ targets []string }

func (r *recorder) Send(_ context.Context, _ notify.Message, target string) error {
	r.targets = append(r.targets, target)
	return nil
}

var prod1 = config.Config{Server: "prod-1"}

func TestSendTest(t *testing.T) {
	slack := &recorder{}
	notifiers := map[string]notify.Notifier{"slack": slack}
	err := sendTest(context.Background(), prod1, notifiers, map[string]string{"slack": "ops,deploys", "email": ""})
	if err != nil || strings.Join(slack.targets, ",") != "ops,deploys" {
		t.Errorf("sent to %v, err %v", slack.targets, err)
	}
	err = sendTest(context.Background(), prod1, notifiers, map[string]string{"email": "a@example.com"})
	if err == nil || !strings.Contains(err.Error(), "not set up") {
		t.Errorf("email without config: %v", err)
	}
	if err := sendTest(context.Background(), prod1, notifiers, map[string]string{}); err == nil {
		t.Error("no targets accepted")
	}
}

func TestSendTestFollowsAllowList(t *testing.T) {
	slack := &recorder{}
	notifiers := map[string]notify.Notifier{"slack": slack}
	cfg := config.Config{Server: "prod-1", Slack: &config.Slack{AllowedChannels: []string{"deploys"}}}
	err := sendTest(context.Background(), cfg, notifiers, map[string]string{"slack": "deploys,general"})
	if err == nil || !strings.Contains(err.Error(), "slack general: not allowed") || strings.Join(slack.targets, ",") != "deploys" {
		t.Errorf("sent to %v, err %v", slack.targets, err)
	}
}

func TestConfigFromEnvAndFlagConflict(t *testing.T) {
	t.Setenv(config.EnvConfig, "server: x\nslack: {token_env: T}\n")
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.String(configFlag, "", "")
	if err := flags.Parse([]string{"-config", "other.yml"}); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(flags, "other.yml"); err == nil {
		t.Error("both BELLOW_CONFIG and -config accepted")
	}
	plain := flag.NewFlagSet("run", flag.ContinueOnError)
	if cfg, err := loadConfig(plain, "bellow.yml"); err != nil || cfg.Server != "x" {
		t.Errorf("env config not used: %v", err)
	}
}

func TestDockerHost(t *testing.T) {
	t.Setenv(envDockerHost, "tcp://proxy:2375")
	if got := dockerHost(""); got != "tcp://proxy:2375" {
		t.Errorf("got %s", got)
	}
	if got := dockerHost("unix:///x.sock"); got != "unix:///x.sock" {
		t.Errorf("config should win, got %s", got)
	}
}
