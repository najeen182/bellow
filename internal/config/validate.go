package config

import (
	"errors"
	"fmt"
	"path"
	"slices"

	"github.com/najeen182/bellow/internal/domain"
)

func (c *Config) validate() error {
	if c.Server == "" {
		return errors.New("server: set a name for this Docker host")
	}
	if c.Settle < 0 || c.Deadline <= c.Settle || c.AnnounceAfter < 0 {
		return errors.New("settle, progress_deadline, announce_after: progress_deadline must be longer than settle, none negative")
	}
	if err := checkPatterns("projects", c.Projects); err != nil {
		return err
	}
	if err := checkPatterns("exclude", c.Exclude); err != nil {
		return err
	}
	if len(c.Notifiers) == 0 {
		return errors.New("notifiers: add at least one, e.g. slack or email")
	}
	names := map[string]bool{}
	for _, n := range c.Notifiers {
		if names[n.Name] {
			return fmt.Errorf("notifiers: name %q used twice", n.Name)
		}
		names[n.Name] = true
		if err := n.validate(); err != nil {
			return fmt.Errorf("notifier %s: %w", n.Name, err)
		}
	}
	return nil
}

func (n Notifier) validate() error {
	if (n.Slack == nil) == (n.Email == nil) {
		return errors.New("set exactly one of slack or email")
	}
	for _, on := range n.On {
		if !slices.Contains(domain.Statuses, domain.Status(on)) {
			return fmt.Errorf("on: unknown status %q, use %v", on, domain.Statuses)
		}
	}
	if err := checkPatterns("projects", n.Projects); err != nil {
		return err
	}
	if n.Slack != nil {
		return oneSecret("slack.webhook_url", n.Slack.WebhookURLEnv, n.Slack.WebhookURLFile, true)
	}
	return n.Email.validate()
}

// kind names the notifier type, used for default names.
func (n Notifier) kind() string {
	if n.Email != nil {
		return "email"
	}
	return "slack"
}

func checkPatterns(field string, patterns []string) error {
	for _, p := range patterns {
		if _, err := path.Match(p, ""); err != nil {
			return fmt.Errorf("%s: bad pattern %q", field, p)
		}
	}
	return nil
}
