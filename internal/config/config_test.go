package config

import (
	"strings"
	"testing"
)

const valid = `
server: prod-1
projects: ["cms-*"]
notifiers:
  - slack: { webhook_url_env: SLACK_URL }
    on: [degraded]
  - name: ops
    email:
      host: smtp.example.com
      username: bellow@example.com
      password_env: SMTP_PASSWORD
      from: bellow@example.com
      to: [ops@example.com]
`

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse([]byte(valid), "test")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Settle != DefaultSettle || cfg.Deadline != DefaultDeadline || cfg.AnnounceAfter != DefaultAnnounceAfter {
		t.Errorf("timing defaults %+v", cfg)
	}
	if cfg.Notifiers[0].Name != "slack-1" || cfg.Notifiers[1].Name != "ops" {
		t.Errorf("names %s %s", cfg.Notifiers[0].Name, cfg.Notifiers[1].Name)
	}
	if e := cfg.Notifiers[1].Email; e.Port != 587 || e.TLS != "starttls" {
		t.Errorf("email defaults %+v", e)
	}
	smtps, err := Parse([]byte(strings.Replace(valid, "host: smtp.example.com", "host: smtp.example.com\n      port: 465", 1)), "test")
	if err != nil || smtps.Notifiers[1].Email.TLS != "tls" {
		t.Errorf("port 465 should default to tls: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := map[string]struct{ from, to, want string }{
		"unknown key":       {"server: prod-1", "server: prod-1\nservers: x", "field servers not found"},
		"bad status":        {"on: [degraded]", "on: [broken]", "unknown status"},
		"bad glob":          {`["cms-*"]`, `["cms-["]`, "bad pattern"},
		"both kinds":        {"slack: { webhook_url_env: SLACK_URL }", "slack: { webhook_url_env: SLACK_URL }\n    email: { host: x }", "exactly one"},
		"no slack secret":   {"{ webhook_url_env: SLACK_URL }", "{}", "webhook_url_env"},
		"plain text login":  {"host: smtp.example.com", "host: smtp.example.com\n      tls: none", "plain text"},
		"display name from": {"from: bellow@example.com", `from: "Bellow <bellow@example.com>"`, "plain address"},
		"deadline < settle": {"server: prod-1", "server: prod-1\nsettle: 20m", "progress_deadline"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(valid, tt.from, tt.to, 1)), "test")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestSecrets(t *testing.T) {
	t.Setenv("SLACK_URL", " https://hooks.example.com/x \n")
	url, err := Slack{WebhookURLEnv: "SLACK_URL"}.WebhookURL()
	if err != nil || url != "https://hooks.example.com/x" {
		t.Errorf("got %q %v", url, err)
	}
	if _, err := (Slack{WebhookURLEnv: "UNSET_VAR_FOR_TEST"}).WebhookURL(); err == nil {
		t.Error("empty env accepted")
	}
	if p, err := (Email{}).Password(); p != "" || err != nil {
		t.Error("no password configured should be empty, no error")
	}
}

func TestParseNeedsNotifier(t *testing.T) {
	if _, err := Parse([]byte("server: prod-1\n"), "test"); err == nil || !strings.Contains(err.Error(), "notifiers") {
		t.Errorf("got %v", err)
	}
}
