package main

import (
	"context"
	"errors"
	"fmt"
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
func watch(ctx context.Context, cfg config.Config, routes []notify.Route, dryRun bool) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Level()}))
	client, err := docker.New(dockerHost(cfg.DockerHost))
	if err != nil {
		return err
	}
	dispatcher := notify.NewDispatcher(routes, log, dryRun)
	go dispatcher.Run(ctx)

	watcher := &app.Watcher{
		Docker: client,
		Options: tracker.Options{
			Timing:        domain.Timing{Settle: cfg.Settle, Deadline: cfg.Deadline},
			AnnounceAfter: cfg.AnnounceAfter,
			Watch: func(project string) bool {
				return notify.MatchAny(cfg.Projects, project, true) && !notify.MatchAny(cfg.Exclude, project, false)
			},
		},
		Server:  cfg.Server,
		Publish: dispatcher.Publish,
		Log:     log,
		Now:     time.Now,
	}
	log.Info("bellow started", "version", version, "notifiers", len(routes), "dry_run", dryRun)
	return watcher.Run(ctx)
}

// sendTest sends one sample update to every notifier, so the config can be
// checked without waiting for a deploy.
func sendTest(ctx context.Context, cfg config.Config, routes []notify.Route) error {
	now := time.Now()
	msg := notify.Message{Server: cfg.Server, At: now, Rollout: domain.Rollout{
		Project: "bellow-test", Status: domain.StatusHealthy,
		Started: now.Add(-42 * time.Second), Finished: now,
		Changes: []domain.Change{{Service: "web", From: "nginx:1.27.4", To: "nginx:1.27.5", Phase: domain.PhaseReady}},
	}}
	var errs []error
	for _, r := range routes {
		if err := r.Notifier.Send(ctx, msg); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", r.Name, err))
			continue
		}
		fmt.Println("sent to", r.Name)
	}
	return errors.Join(errs...)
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
