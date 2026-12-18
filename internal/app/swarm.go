package app

import (
	"context"
	"time"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

// pausedCheckEvery is how often services whose update paused are checked
// for having come up after all.
const pausedCheckEvery = 5 * time.Second

// services lists the Swarm services already there. A failure, such as a
// socket proxy that doesn't allow services, is logged once and Swarm is
// left out.
func (w *Watcher) services(ctx context.Context) []domain.Container {
	services, err := w.Docker.Services(ctx)
	if err != nil {
		w.Log.Warn("can't list swarm services; on a swarm manager, allow SERVICES and TASKS in the socket proxy, elsewhere allow INFO", "err", err)
	}
	return services
}

// completeService inspects the service behind a Swarm update event. A
// service that is already gone is skipped, and so is one that can't be
// read, since without its stack the update can't be placed.
func (w *Watcher) completeService(ctx context.Context, e tracker.Event) (tracker.Event, bool) {
	full, found, err := w.Docker.CompleteService(ctx, e)
	if err != nil {
		w.Log.Warn("inspect service failed, skipping update", "service", e.Container.Name, "err", err)
		return e, false
	}
	return full, found
}

// checkPaused asks Docker whether each service whose update paused now
// runs its new version, and tells the tracker. A failed check counts as
// down, so recovery is only reported on evidence.
func (w *Watcher) checkPaused(ctx context.Context, tr *tracker.Tracker) {
	for _, service := range tr.Paused() {
		action := tracker.ActionTasksDown
		running, err := w.Docker.TasksRunning(ctx, service)
		if err != nil {
			w.Log.Warn("checking paused service failed", "service", service.Name, "err", err)
		}
		if running {
			action = tracker.ActionTasksRunning
		}
		tr.Handle(tracker.Event{Action: action, Container: service, Time: w.Now()})
	}
}
