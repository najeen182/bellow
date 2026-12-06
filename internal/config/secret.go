package config

import (
	"fmt"
	"os"
	"strings"
)

// readSecret returns the secret from env or file, trimmed. It names where
// it looked on failure, never the value.
func readSecret(env, file string) (string, error) {
	if env != "" {
		value := strings.TrimSpace(os.Getenv(env))
		if value == "" {
			return "", fmt.Errorf("environment variable %s is empty", env)
		}
		return value, nil
	}
	if file == "" {
		return "", nil
	}
	data, err := os.ReadFile(file) //nolint:gosec // the operator chooses this path in the config
	if err != nil {
		return "", fmt.Errorf("read secret file: %w", err)
	}
	value := strings.TrimSpace(string(data))
	if value == "" {
		return "", fmt.Errorf("secret file %s is empty", file)
	}
	return value, nil
}

// WebhookURL reads the Slack webhook URL.
func (s Slack) WebhookURL() (string, error) {
	return readSecret(s.WebhookURLEnv, s.WebhookURLFile)
}

// Password reads the SMTP password, if one is configured.
func (e Email) Password() (string, error) {
	return readSecret(e.PasswordEnv, e.PasswordFile)
}
