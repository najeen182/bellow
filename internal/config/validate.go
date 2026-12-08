package config

import "errors"

func (c *Config) validate() error {
	if c.Server == "" {
		return errors.New("server: set a name for this Docker host")
	}
	if c.Settle < 0 || c.Deadline <= c.Settle || c.AnnounceAfter < 0 {
		return errors.New("settle, progress_deadline, announce_after: progress_deadline must be longer than settle, none negative")
	}
	if err := c.RateLimit.validate(); err != nil {
		return err
	}
	if c.Slack == nil && c.Email == nil && c.Webhooks == nil {
		return errors.New("set up slack, email or webhooks")
	}
	if err := validateWebhooks(c.Webhooks); err != nil {
		return err
	}
	if c.Slack != nil {
		if err := oneSecret("slack.token", c.Slack.TokenEnv, c.Slack.TokenFile, true); err != nil {
			return err
		}
		if err := validateAllowed("slack.allowed_channels", c.Slack.AllowedChannels, validSlackChannel); err != nil {
			return err
		}
	}
	if c.Email != nil {
		if err := c.Email.validate(); err != nil {
			return err
		}
	}
	return c.validateProjects()
}
