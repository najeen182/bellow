package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
)

const httpTimeout = 15 * time.Second

// buildRoutes turns the configured notifiers into routes, reading their
// secrets now so a missing one fails at startup, not at the first deploy.
func buildRoutes(cfg config.Config) ([]notify.Route, error) {
	client := &http.Client{Timeout: httpTimeout}
	routes := make([]notify.Route, 0, len(cfg.Notifiers))
	for _, n := range cfg.Notifiers {
		notifier, err := buildNotifier(n, client)
		if err != nil {
			return nil, fmt.Errorf("notifier %s: %w", n.Name, err)
		}
		on := make([]domain.Status, 0, len(n.On))
		for _, s := range n.On {
			on = append(on, domain.Status(s))
		}
		routes = append(routes, notify.Route{Name: n.Name, Notifier: notifier, On: on, Projects: n.Projects})
	}
	return routes, nil
}

func buildNotifier(n config.Notifier, client *http.Client) (notify.Notifier, error) {
	if n.Slack != nil {
		hook, err := n.Slack.WebhookURL()
		if err != nil {
			return nil, err
		}
		if u, err := url.Parse(hook); err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, errors.New("slack webhook must be an https:// URL")
		}
		return notify.Slack{URL: hook, Client: client}, nil
	}
	e := n.Email
	password, err := e.Password()
	if err != nil {
		return nil, err
	}
	return notify.Email{
		Host: e.Host, Port: e.Port, TLS: e.TLS,
		Username: e.Username, Password: password,
		From: e.From, To: e.To,
	}, nil
}
