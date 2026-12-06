package main

import (
	"flag"
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/config"
)

func TestBuildRoutesNeedsHTTPS(t *testing.T) {
	cfg := config.Config{Notifiers: []config.Notifier{{Name: "s", Slack: &config.Slack{WebhookURLEnv: "TEST_HOOK"}}}}
	t.Setenv("TEST_HOOK", "http://hooks.example.com/x")
	if _, err := buildRoutes(cfg); err == nil || !strings.Contains(err.Error(), "https") {
		t.Errorf("plain http webhook accepted: %v", err)
	}
	t.Setenv("TEST_HOOK", "https://hooks.example.com/x")
	routes, err := buildRoutes(cfg)
	if err != nil || len(routes) != 1 || routes[0].Name != "s" {
		t.Errorf("got %+v %v", routes, err)
	}
}

func TestConfigFromEnvAndFlagConflict(t *testing.T) {
	t.Setenv(config.EnvConfig, "server: x\nnotifiers: [{slack: {webhook_url_env: H}}]\n")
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
