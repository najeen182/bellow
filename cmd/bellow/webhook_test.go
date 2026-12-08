package main

import (
	"context"
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/notify"
)

const hookConfig = "server: prod-1\nwebhooks:\n  ops:\n    url_env: BELLOW_TEST_HOOK_URL\n"

func TestBuildWebhookNeedsHTTPS(t *testing.T) {
	t.Setenv("BELLOW_TEST_HOOK_URL", "http://hooks.example.com/x")
	cfg, err := config.Parse([]byte(hookConfig), "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := buildNotifiers(cfg); err == nil || !strings.Contains(err.Error(), "https") {
		t.Errorf("plain http accepted: %v", err)
	}
	t.Setenv("BELLOW_TEST_HOOK_URL", "https://hooks.example.com/x")
	notifiers, err := buildNotifiers(cfg)
	if err != nil || notifiers["webhook"] == nil {
		t.Errorf("notifiers %v, err %v", notifiers, err)
	}
}

func TestSendTestWebhookOnlyConfigured(t *testing.T) {
	cfg, err := config.Parse([]byte(hookConfig), "test")
	if err != nil {
		t.Fatal(err)
	}
	hook := &recorder{}
	notifiers := map[string]notify.Notifier{"webhook": hook}
	err = sendTest(context.Background(), cfg, notifiers, map[string]string{"webhook": "ops,pager"})
	if err == nil || !strings.Contains(err.Error(), "webhook pager: not allowed") || strings.Join(hook.targets, ",") != "ops" {
		t.Errorf("sent to %v, err %v", hook.targets, err)
	}
}
