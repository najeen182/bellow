package config

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
)

const httpsScheme = "https"

// Webhook is one endpoint labels can name with bellow.webhook. Its URL is a
// secret, because receivers often take a token in it.
type Webhook struct {
	URLEnv  string `yaml:"url_env"`
	URLFile string `yaml:"url_file"`
	// SecretEnv and SecretFile hold the key requests are signed with.
	// Without one, requests go out unsigned.
	SecretEnv  string `yaml:"secret_env"`
	SecretFile string `yaml:"secret_file"`
}

func validateWebhooks(hooks map[string]Webhook) error {
	if hooks != nil && len(hooks) == 0 {
		return errors.New("webhooks: list at least one, or leave it out")
	}
	for name, w := range hooks {
		if !domain.ValidTarget(domain.ChannelWebhook, name) {
			return fmt.Errorf("webhooks: %q is not a valid name, use lowercase letters, digits, - and _", name)
		}
		field := "webhooks." + name
		if err := oneSecret(field+".url", w.URLEnv, w.URLFile, true); err != nil {
			return err
		}
		if err := oneSecret(field+".secret", w.SecretEnv, w.SecretFile, false); err != nil {
			return err
		}
	}
	return nil
}

// webhookNames lists the configured webhooks, which are all labels may name.
func (c Config) webhookNames() []string {
	return slices.Sorted(maps.Keys(c.Webhooks))
}

// WebhookEndpoints reads each webhook's URL and signing secret. A URL that
// isn't https is refused, without repeating it in the error.
func (c Config) WebhookEndpoints() (map[string]notify.WebhookEndpoint, error) {
	endpoints := map[string]notify.WebhookEndpoint{}
	for name, w := range c.Webhooks {
		field := "webhooks." + name
		target, err := readSecret(w.URLEnv, w.URLFile)
		if err != nil {
			return nil, fmt.Errorf("%s.url: %w", field, err)
		}
		if !httpsURL(target) {
			return nil, fmt.Errorf("%s.url: not an https URL", field)
		}
		secret, err := readSecret(w.SecretEnv, w.SecretFile)
		if err != nil {
			return nil, fmt.Errorf("%s.secret: %w", field, err)
		}
		endpoints[name] = notify.WebhookEndpoint{URL: target, Secret: secret}
	}
	return endpoints, nil
}

func httpsURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == httpsScheme && u.Host != ""
}
