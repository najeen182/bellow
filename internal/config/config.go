// Package config loads and checks bellow's configuration.
package config

import (
	"log/slog"
	"time"
)

// Defaults, documented in the README.
const (
	DefaultConfigFile    = "bellow.yml"
	DefaultSettle        = 30 * time.Second
	DefaultDeadline      = 10 * time.Minute
	DefaultAnnounceAfter = 10 * time.Second
	DefaultLogLevel      = "info"
	DefaultSMTPPort      = 587
	smtpsPort            = 465
)

// Config is the whole bellow.yml. It says how to reach Slack, the mail
// server and webhooks; which stacks are notified, and where, is up to their
// labels.
type Config struct {
	// Server names this Docker host in messages, e.g. "prod-1".
	Server        string        `yaml:"server"`
	DockerHost    string        `yaml:"docker_host"`
	Settle        time.Duration `yaml:"settle"`
	Deadline      time.Duration `yaml:"progress_deadline"`
	AnnounceAfter time.Duration `yaml:"announce_after"`
	LogLevel      string        `yaml:"log_level"`
	RateLimit     RateLimit     `yaml:"rate_limit"`
	Slack         *Slack        `yaml:"slack"`
	Email         *Email        `yaml:"email"`
	// Webhooks are named endpoints, so labels never carry a URL.
	Webhooks map[string]Webhook `yaml:"webhooks"`
	// Projects pins projects to exact targets; see Project.
	Projects map[string]Project `yaml:"projects"`
}

// Slack is a bot token with the chat:write scope. The token is a secret.
type Slack struct {
	TokenEnv  string `yaml:"token_env"`
	TokenFile string `yaml:"token_file"`
	// AllowedChannels limits the channels labels may name. Empty allows any.
	AllowedChannels []string `yaml:"allowed_channels"`
}

// Email is the SMTP server mail is sent through.
type Email struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	TLS          string `yaml:"tls"`
	Username     string `yaml:"username"`
	PasswordEnv  string `yaml:"password_env"`
	PasswordFile string `yaml:"password_file"`
	From         string `yaml:"from"`
	// AllowedDomains limits the addresses labels may name. Empty allows any.
	AllowedDomains []string `yaml:"allowed_domains"`
}

// Level returns the configured log level.
func (c Config) Level() slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		return slog.LevelInfo
	}
	return level
}
