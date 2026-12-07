package app

import (
	"context"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

// services lists the Swarm services already there. A failure, such as a
// socket proxy that doesn't allow services, is logged once and Swarm is
// left out.
func (w *Watcher) services(ctx context.Context) []domain.Container {
	services, err := w.Docker.Services(ctx)
	if err != nil {
		w.Log.Warn("can't list swarm services; on a swarm manager, allow SERVICES and TASKS in the socket proxy", "err", err)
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
