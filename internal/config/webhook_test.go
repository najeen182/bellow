package config

import (
	"strings"
	"testing"
)

const hooked = valid + `webhooks:
  ops:
    url_env: BELLOW_TEST_HOOK_URL
    secret_env: BELLOW_TEST_HOOK_SECRET
projects:
  shop:
    webhook: [ops]
`

func TestWebhookEndpoints(t *testing.T) {
	t.Setenv("BELLOW_TEST_HOOK_URL", "https://hooks.example.com/x?token=t")
	t.Setenv("BELLOW_TEST_HOOK_SECRET", "shh")
	cfg, err := Parse([]byte(hooked), "test")
	if err != nil {
		t.Fatal(err)
	}
	endpoints, err := cfg.WebhookEndpoints()
	if err != nil || endpoints["ops"].URL != "https://hooks.example.com/x?token=t" || endpoints["ops"].Secret != "shh" {
		t.Fatalf("endpoints %v, err %v", endpoints, err)
	}
	p := cfg.Policy()
	if !p.Allows("blog", "webhook", "ops") || p.Allows("blog", "webhook", "other") || p.Allows("shop", "slack", "ops") {
		t.Errorf("policy %+v", p)
	}
}

func TestWebhookURLMustBeHTTPS(t *testing.T) {
	for _, raw := range []string{"http://hooks.example.com/x?token=t", "hooks.example.com/x", "https://"} {
		t.Setenv("BELLOW_TEST_HOOK_URL", raw)
		t.Setenv("BELLOW_TEST_HOOK_SECRET", "shh")
		cfg, err := Parse([]byte(hooked), "test")
		if err != nil {
			t.Fatal(err)
		}
		_, err = cfg.WebhookEndpoints()
		if err == nil || strings.Contains(err.Error(), "hooks.example.com") {
			t.Errorf("%s: got %v", raw, err)
		}
	}
}

func TestWebhookErrors(t *testing.T) {
	tests := map[string]struct{ from, to, want string }{
		"bad name":      {"  ops:\n", "  Ops:\n", "not a valid name"},
		"no url":        {"    url_env: BELLOW_TEST_HOOK_URL\n", "", "webhooks.ops.url"},
		"both urls":     {"url_env: BELLOW_TEST_HOOK_URL", "url_env: A\n    url_file: /b", "not both"},
		"empty":         {"  ops:\n    url_env: BELLOW_TEST_HOOK_URL\n    secret_env: BELLOW_TEST_HOOK_SECRET\n", "  {}\n", "at least one"},
		"pin unknown":   {"webhook: [ops]", "webhook: [pager]", "not in webhooks"},
		"url in config": {"url_env: BELLOW_TEST_HOOK_URL", "url: https://hooks.example.com/x", "field url not found"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(hooked, tt.from, tt.to, 1)), "test")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestWebhooksAlone(t *testing.T) {
	only := "server: prod-1\nwebhooks:\n  ops:\n    url_file: /run/secrets/hook\n"
	if _, err := Parse([]byte(only), "test"); err != nil {
		t.Errorf("webhooks without slack or email: %v", err)
	}
}
