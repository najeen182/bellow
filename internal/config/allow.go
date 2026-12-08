package config

import (
	"fmt"

	"github.com/najeen182/bellow/internal/domain"
)

// Allowlists returns what labels may send to, per configured channel.
func (c Config) Allowlists() domain.Allowlists {
	allow := domain.Allowlists{}
	if c.Slack != nil {
		allow[domain.ChannelSlack] = c.Slack.AllowedChannels
	}
	if c.Email != nil {
		allow[domain.ChannelEmail] = c.Email.AllowedDomains
	}
	if len(c.Webhooks) > 0 {
		allow[domain.ChannelWebhook] = c.webhookNames()
	}
	return allow
}

func validSlackChannel(entry string) bool {
	return domain.ValidTarget(domain.ChannelSlack, entry)
}

// validateAllowed checks an allow list. An empty list that is written out
// reads like "allow nothing" but would allow everything, so it is refused.
func validateAllowed(field string, entries []string, valid func(string) bool) error {
	if entries != nil && len(entries) == 0 {
		return fmt.Errorf("%s: list at least one entry, or leave it out to allow any", field)
	}
	for _, entry := range entries {
		if !valid(entry) {
			return fmt.Errorf("%s: %q is not valid", field, entry)
		}
	}
	return nil
}
