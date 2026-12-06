package notify

import (
	"context"
	"log/slog"
	"time"
)

const (
	queueSize    = 100
	sendTimeout  = 30 * time.Second
	sendAttempts = 3
	firstBackoff = 2 * time.Second
)

type delivery struct {
	route Route
	msg   Message
}

// Dispatcher queues messages and sends them in the background, so a slow
// mail server never holds up event handling.
type Dispatcher struct {
	routes  []Route
	log     *slog.Logger
	dryRun  bool
	backoff time.Duration
	queue   chan delivery
}

// NewDispatcher sends to routes. With dryRun it only logs.
func NewDispatcher(routes []Route, log *slog.Logger, dryRun bool) *Dispatcher {
	return &Dispatcher{routes: routes, log: log, dryRun: dryRun, backoff: firstBackoff, queue: make(chan delivery, queueSize)}
}

// Publish queues m for every route that wants it. It never blocks: when the
// queue is full the message is dropped and logged.
func (d *Dispatcher) Publish(m Message) {
	for _, route := range d.routes {
		if !route.Wants(m) {
			continue
		}
		select {
		case d.queue <- delivery{route, m}:
		default:
			d.log.Warn("notification queue full, dropping", "notifier", route.Name, "project", m.Rollout.Project)
		}
	}
}

// Run sends queued messages until ctx ends.
func (d *Dispatcher) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-d.queue:
			d.deliver(ctx, job)
		}
	}
}

func (d *Dispatcher) deliver(ctx context.Context, job delivery) {
	log := d.log.With("notifier", job.route.Name, "project", job.msg.Rollout.Project, "status", job.msg.Rollout.Status)
	if d.dryRun {
		log.Info("would notify", "text", Headline(job.msg))
		return
	}
	wait := d.backoff
	for attempt := 1; ; attempt++ {
		err := d.send(ctx, job)
		if err == nil {
			log.Info("notified")
			return
		}
		if attempt == sendAttempts || ctx.Err() != nil {
			log.Error("notify failed", "attempts", attempt, "err", err)
			return
		}
		log.Warn("notify failed, retrying", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
		wait *= 2
	}
}

func (d *Dispatcher) send(ctx context.Context, job delivery) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return job.route.Notifier.Send(ctx, job.msg)
}
