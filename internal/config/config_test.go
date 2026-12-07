package config

import (
	"strings"
	"testing"
)

const valid = `
server: prod-1
slack:
  token_env: SLACK_BOT_TOKEN
email:
  host: smtp.example.com
  username: bellow@example.com
  password_env: SMTP_PASSWORD
  from: bellow@example.com
`

func TestParseDefaults(t *testing.T) {
	cfg, err := Parse([]byte(valid), "test")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Settle != DefaultSettle || cfg.Deadline != DefaultDeadline || cfg.AnnounceAfter != DefaultAnnounceAfter {
		t.Errorf("timing defaults %+v", cfg)
	}
	if cfg.RateLimit != (RateLimit{PerTarget: DefaultRatePerTarget, Window: DefaultRateWindow}) {
		t.Errorf("rate limit defaults %+v", cfg.RateLimit)
	}
	if cfg.Email.Port != 587 || cfg.Email.TLS != "starttls" {
		t.Errorf("email defaults %+v", cfg.Email)
	}
	smtps, err := Parse([]byte(strings.Replace(valid, "host: smtp.example.com", "host: smtp.example.com\n  port: 465", 1)), "test")
	if err != nil || smtps.Email.TLS != "tls" {
		t.Errorf("port 465 should default to tls: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := map[string]struct{ from, to, want string }{
		"unknown key":       {"server: prod-1", "server: prod-1\nservers: x", "field servers not found"},
		"no slack secret":   {"token_env: SLACK_BOT_TOKEN", "token_env: \"\"", "slack.token_env"},
		"both secrets":      {"token_env: SLACK_BOT_TOKEN", "token_env: A\n  token_file: /b", "not both"},
		"plain text login":  {"host: smtp.example.com", "host: smtp.example.com\n  tls: none", "plain text"},
		"unknown tls":       {"host: smtp.example.com", "host: smtp.example.com\n  tls: ssl", "email.tls"},
		"display name from": {"from: bellow@example.com", `from: "Bellow <bellow@example.com>"`, "plain address"},
		"no password":       {"password_env: SMTP_PASSWORD", "", "email.password"},
		"deadline < settle": {"server: prod-1", "server: prod-1\nsettle: 20m", "progress_deadline"},
		"bad channel":       {"token_env: SLACK_BOT_TOKEN", "token_env: S\n  allowed_channels: [\"Not A Channel\"]", "slack.allowed_channels"},
		"empty channels":    {"token_env: SLACK_BOT_TOKEN", "token_env: S\n  allowed_channels: []", "at least one"},
		"address as domain": {"from: bellow@example.com", "from: bellow@example.com\n  allowed_domains: [ops@example.com]", "email.allowed_domains"},
		"negative rate":     {"server: prod-1", "server: prod-1\nrate_limit: {per_target: -1}", "rate_limit"},
		"empty domains":     {"from: bellow@example.com", "from: bellow@example.com\n  allowed_domains: []", "at least one"},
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

func TestAllowlists(t *testing.T) {
	yaml := strings.Replace(valid, "token_env: SLACK_BOT_TOKEN", "token_env: S\n  allowed_channels: [deploys]", 1)
	yaml = strings.Replace(yaml, "from: bellow@example.com", "from: bellow@example.com\n  allowed_domains: [example.com]", 1)
	cfg, err := Parse([]byte(yaml), "test")
	if err != nil {
		t.Fatal(err)
	}
	allow := cfg.Allowlists()
	if !allow.Allows("slack", "deploys") || allow.Allows("slack", "general") || allow.Allows("email", "x@gmail.com") {
		t.Errorf("allowlists %v", allow)
	}
}

func TestParseNeedsAChannel(t *testing.T) {
	if _, err := Parse([]byte("server: prod-1\n"), "test"); err == nil || !strings.Contains(err.Error(), "slack, email") {
		t.Errorf("got %v", err)
	}
}

func TestSecrets(t *testing.T) {
	t.Setenv("TEST_TOKEN", " xoxb-123 \n")
	token, err := Slack{TokenEnv: "TEST_TOKEN"}.Token()
	if err != nil || token != "xoxb-123" {
		t.Errorf("got %q %v", token, err)
	}
	if _, err := (Slack{TokenEnv: "UNSET_VAR_FOR_TEST"}).Token(); err == nil {
		t.Error("empty env accepted")
	}
	if p, err := (Email{}).Password(); p != "" || err != nil {
		t.Error("no password configured should be empty, no error")
	}
}
