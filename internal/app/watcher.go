// Package app wires Docker events through the tracker to the notifiers.
package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
	"github.com/najeen182/bellow/internal/tracker"
)

const (
	// tickEvery is how often settling services and deadlines are checked.
	tickEvery  = time.Second
	eventQueue = 256
)

// Docker is the part of the Docker API bellow reads.
type Docker interface {
	Containers(ctx context.Context) ([]domain.Container, error)
	Inspect(ctx context.Context, c domain.Container) (full domain.Container, found bool, err error)
	Events(ctx context.Context, since time.Time, fn func(tracker.Event)) (time.Time, error)
	Services(ctx context.Context) ([]domain.Container, error)
	CompleteService(ctx context.Context, e tracker.Event) (tracker.Event, bool, error)
	TasksRunning(ctx context.Context, service domain.Container) (bool, error)
}

// Watcher follows one Docker host and publishes rollout updates.
type Watcher struct {
	Docker  Docker
	Options tracker.Options
	Server  string
	Publish func(notify.Message)
	Log     *slog.Logger
	Now     func() time.Time
}

// Run watches until ctx ends.
func (w *Watcher) Run(ctx context.Context) error {
	tr := tracker.New(w.Options, func(r domain.Rollout) {
		w.Log.Info("rollout", "project", r.Project, "status", r.Status, "reason", r.Reason)
		w.Publish(notify.Message{Server: w.Server, Rollout: r, At: w.Now()})
	})
	since := w.Now()
	containers, err := w.baseline(ctx)
	if err != nil {
		return err
	}
	services := w.services(ctx)
	tr.Baseline(append(containers, services...))
	w.Log.Info("watching", "server", w.Server, "containers", len(containers), "swarm_services", len(services))

	events := make(chan tracker.Event, eventQueue)
	go w.stream(ctx, since, events)
	ticker, pausedTicker := time.NewTicker(tickEvery), time.NewTicker(pausedCheckEvery)
	defer ticker.Stop()
	defer pausedTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case e := <-events:
			tr.Handle(e)
		case <-ticker.C:
			tr.Tick(w.Now())
		case <-pausedTicker.C:
			w.checkPaused(ctx, tr)
		}
	}
}

// baseline lists the containers already there, retrying while Docker or
// the socket proxy is still starting.
func (w *Watcher) baseline(ctx context.Context) ([]domain.Container, error) {
	var containers []domain.Container
	err := retry(ctx, w.Log, "list containers", func() error {
		var err error
		containers, err = w.Docker.Containers(ctx)
		return err
	})
	return containers, err
}
