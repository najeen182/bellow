package notify

import (
	"context"
	"time"
)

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
	log := d.log.With("project", job.msg.Rollout.Project, "status", job.msg.Rollout.Status,
		"channel", job.channel, "target", job.target)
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
	return d.notifiers[job.channel].Send(ctx, job.msg, job.target)
}
