package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/najeen182/bellow/internal/app"
	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/docker"
	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
	"github.com/najeen182/bellow/internal/tracker"
)

const envDockerHost = "DOCKER_HOST"

// watch runs bellow until ctx ends.
func watch(ctx context.Context, cfg config.Config, notifiers map[string]notify.Notifier, dryRun bool) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Level()}))
	client, err := docker.New(dockerHost(cfg.DockerHost))
	if err != nil {
		return err
	}
	dispatcher := notify.NewDispatcher(notifiers, log, notify.Options{
		Allow: cfg.Allowlists(), Limit: cfg.RateLimit.Limit(), DryRun: dryRun,
	})
	go dispatcher.Run(ctx)

	watcher := &app.Watcher{
		Docker: client,
		Options: tracker.Options{
			Timing:        domain.Timing{Settle: cfg.Settle, Deadline: cfg.Deadline},
			AnnounceAfter: cfg.AnnounceAfter,
		},
		Server:  cfg.Server,
		Publish: dispatcher.Publish,
		Log:     log,
		Now:     time.Now,
	}
	channels := make([]string, 0, len(notifiers))
	for channel := range notifiers {
		channels = append(channels, channel)
	}
	log.Info("bellow started", "version", version, "channels", channels, "dry_run", dryRun)
	return watcher.Run(ctx)
}

// dockerHost picks the config value, then DOCKER_HOST, then the local socket.
func dockerHost(configured string) string {
	for _, host := range []string{configured, os.Getenv(envDockerHost)} {
		if host != "" {
			return host
		}
	}
	return docker.DefaultHost
}
