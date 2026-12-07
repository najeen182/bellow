package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/najeen182/bellow/internal/tracker"
)

const (
	minBackoff = time.Second
	maxBackoff = 30 * time.Second
)

// stream feeds events into out until ctx ends. When the stream drops it
// reconnects with backoff and resumes after the last event seen, so
// nothing is missed or repeated.
func (w *Watcher) stream(ctx context.Context, since time.Time, out chan<- tracker.Event) {
	wait := minBackoff
	for {
		started := time.Now()
		var err error
		since, err = w.Docker.Events(ctx, since, func(e tracker.Event) {
			if e, ok := w.complete(ctx, e); ok {
				select {
				case out <- e:
				case <-ctx.Done():
				}
			}
		})
		if ctx.Err() != nil {
			return
		}
		if time.Since(started) > maxBackoff {
			wait = minBackoff
		}
		w.Log.Warn("event stream lost, reconnecting", "in", wait, "err", err)
		if !sleep(ctx, wait) {
			return
		}
		wait = min(wait*2, maxBackoff)
	}
}

// complete inspects newly created containers and Swarm services, which
// events describe only partly. One that is already gone is skipped.
func (w *Watcher) complete(ctx context.Context, e tracker.Event) (tracker.Event, bool) {
	if e.Container.Swarm {
		return w.completeService(ctx, e)
	}
	if e.Action != tracker.ActionCreate {
		return e, true
	}
	full, found, err := w.Docker.Inspect(ctx, e.Container)
	switch {
	case err != nil:
		w.Log.Warn("inspect failed, assuming no health check", "container", e.Container.Name, "err", err)
		return e, true
	case !found:
		return e, false
	}
	e.Container = full
	return e, true
}

// retry calls fn until it succeeds or ctx ends, backing off between tries.
func retry(ctx context.Context, log *slog.Logger, what string, fn func() error) error {
	wait := minBackoff
	for {
		err := fn()
		if err == nil {
			return nil
		}
		log.Warn(what+" failed, retrying", "in", wait, "err", err)
		if !sleep(ctx, wait) {
			return ctx.Err()
		}
		wait = min(wait*2, maxBackoff)
	}
}

// sleep waits for d and reports false if ctx ended first.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
