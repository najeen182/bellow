package config

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/najeen182/bellow/internal/notify"
)

// EnvConfig holds the whole config as YAML, for setups where mounting a
// file is awkward, like Portainer stacks deployed from Git.
const EnvConfig = "BELLOW_CONFIG"

// Load reads, defaults and validates a config file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the operator chooses this path with -config
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return Parse(data, path)
}

// Parse decodes, defaults and validates config YAML. source names where it
// came from in error messages.
func Parse(data []byte, source string) (Config, error) {
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", source, err)
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", source, err)
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server == "" {
		c.Server, _ = os.Hostname() // only a label; empty is caught by validate
	}
	setDefault(&c.LogLevel, DefaultLogLevel)
	setDuration(&c.Settle, DefaultSettle)
	setDuration(&c.Deadline, DefaultDeadline)
	setDuration(&c.AnnounceAfter, DefaultAnnounceAfter)
	for i := range c.Notifiers {
		n := &c.Notifiers[i]
		setDefault(&n.Name, fmt.Sprintf("%s-%d", n.kind(), i+1))
		if n.Email != nil {
			n.Email.applyDefaults()
		}
	}
}

func (e *Email) applyDefaults() {
	if e.Port == 0 {
		e.Port = DefaultSMTPPort
	}
	if e.TLS == "" {
		e.TLS = notify.TLSStartTLS
		if e.Port == smtpsPort {
			e.TLS = notify.TLSImplicit
		}
	}
	e.TLS = strings.ToLower(e.TLS)
}

func setDefault(field *string, value string) {
	if *field == "" {
		*field = value
	}
}

func setDuration[T ~int64](field *T, value T) {
	if *field == 0 {
		*field = value
	}
}
