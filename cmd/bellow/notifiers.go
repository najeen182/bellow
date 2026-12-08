package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
)

const httpTimeout = 15 * time.Second

// buildNotifiers sets up each configured channel, reading its secrets now
// so a missing one fails at startup, not at the first deploy.
func buildNotifiers(cfg config.Config) (map[string]notify.Notifier, error) {
	notifiers := map[string]notify.Notifier{}
	if cfg.Slack != nil {
		token, err := cfg.Slack.Token()
		if err != nil {
			return nil, fmt.Errorf("slack: %w", err)
		}
		notifiers[domain.ChannelSlack] = notify.NewSlack(token, &http.Client{Timeout: httpTimeout}, notify.SlackAPI)
	}
	if e := cfg.Email; e != nil {
		password, err := e.Password()
		if err != nil {
			return nil, fmt.Errorf("email: %w", err)
		}
		notifiers[domain.ChannelEmail] = notify.Email{
			Host: e.Host, Port: e.Port, TLS: e.TLS,
			Username: e.Username, Password: password, From: e.From,
		}
	}
	if len(cfg.Webhooks) > 0 {
		endpoints, err := cfg.WebhookEndpoints()
		if err != nil {
			return nil, err
		}
		notifiers[domain.ChannelWebhook] = notify.NewWebhook(endpoints, &http.Client{Timeout: httpTimeout}, time.Now)
	}
	return notifiers, nil
}
