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

// Config is the whole bellow.yml.
type Config struct {
	// Server names this Docker host in messages, e.g. "prod-1".
	Server     string `yaml:"server"`
	DockerHost string `yaml:"docker_host"`
	// Projects and Exclude are glob patterns on compose project names.
	Projects      []string      `yaml:"projects"`
	Exclude       []string      `yaml:"exclude"`
	Settle        time.Duration `yaml:"settle"`
	Deadline      time.Duration `yaml:"progress_deadline"`
	AnnounceAfter time.Duration `yaml:"announce_after"`
	LogLevel      string        `yaml:"log_level"`
	Notifiers     []Notifier    `yaml:"notifiers"`
}

// Notifier is one destination. Exactly one of Slack or Email is set.
type Notifier struct {
	Name     string   `yaml:"name"`
	On       []string `yaml:"on"`
	Projects []string `yaml:"projects"`
	Slack    *Slack   `yaml:"slack"`
	Email    *Email   `yaml:"email"`
}

// Slack is an incoming webhook. The URL is a secret.
type Slack struct {
	WebhookURLEnv  string `yaml:"webhook_url_env"`
	WebhookURLFile string `yaml:"webhook_url_file"`
}

// Email is an SMTP server and who to mail.
type Email struct {
	Host         string   `yaml:"host"`
	Port         int      `yaml:"port"`
	TLS          string   `yaml:"tls"`
	Username     string   `yaml:"username"`
	PasswordEnv  string   `yaml:"password_env"`
	PasswordFile string   `yaml:"password_file"`
	From         string   `yaml:"from"`
	To           []string `yaml:"to"`
}

// Level returns the configured log level.
func (c Config) Level() slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		return slog.LevelInfo
	}
	return level
}
