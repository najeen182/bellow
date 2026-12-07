package notify

import (
	"log/slog"

	"github.com/najeen182/bellow/internal/domain"
)

// queueTargets queues m for each of sub's targets not queued yet. Targets
// outside the allow list or over the rate limit are dropped here, before
// they take a queue slot.
func (d *Dispatcher) queueTargets(log *slog.Logger, sub domain.Subscription, m Message, queued map[string]bool) {
	for _, target := range sub.Targets {
		key := sub.Channel + "|" + target
		if queued[key] {
			continue
		}
		queued[key] = true
		if !d.allow.Allows(m.Rollout.Project, sub.Channel, target) {
			log.Warn("label names a target the config does not allow, skipping", "channel", sub.Channel, "target", target)
			continue
		}
		if !d.limit.allow(key, m.Rollout.Key(), m.At) {
			log.Warn("rate limit reached for target, skipping", "channel", sub.Channel, "target", target)
			continue
		}
		d.enqueue(log, delivery{channel: sub.Channel, target: target, msg: m})
	}
}

func (d *Dispatcher) enqueue(log *slog.Logger, job delivery) {
	select {
	case d.queue <- job:
	default:
		log.Warn("notification queue full, dropping", "channel", job.channel, "target", job.target)
	}
}
