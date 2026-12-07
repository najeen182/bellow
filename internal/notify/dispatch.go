package notify

import (
	"log/slog"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	queueSize    = 100
	sendTimeout  = 30 * time.Second
	sendAttempts = 3
	firstBackoff = 2 * time.Second
)

type delivery struct {
	channel string
	target  string
	msg     Message
}

// Dispatcher works out who a message is for from the project's labels and
// sends it in the background, so a slow mail server never holds up event
// handling.
type Dispatcher struct {
	notifiers map[string]Notifier
	allow     domain.Allowlists
	limit     *limiter
	log       *slog.Logger
	dryRun    bool
	backoff   time.Duration
	queue     chan delivery
}

// Options say where labels may send and how often.
type Options struct {
	Allow domain.Allowlists
	Limit Limit
	// DryRun logs messages instead of sending them.
	DryRun bool
}

// NewDispatcher sends through notifiers, keyed by channel name.
func NewDispatcher(notifiers map[string]Notifier, log *slog.Logger, opts Options) *Dispatcher {
	return &Dispatcher{
		notifiers: notifiers, allow: opts.Allow, limit: newLimiter(opts.Limit), log: log,
		dryRun: opts.DryRun, backoff: firstBackoff, queue: make(chan delivery, queueSize),
	}
}

// Publish queues m for every target its labels subscribe. It never blocks:
// when the queue is full the message is dropped and logged.
func (d *Dispatcher) Publish(m Message) {
	log := d.log.With("project", m.Rollout.Project, "status", m.Rollout.Status)
	subs, errs := domain.Subscriptions(m.Rollout.LabelSets...)
	for _, err := range errs {
		log.Warn("ignoring bad label", "err", err)
	}
	if len(subs) == 0 {
		log.Debug("not subscribed, set " + domain.LabelEnabled + " to notify")
		return
	}
	queued := map[string]bool{} // two services may name the same target
	for _, sub := range subs {
		if !sub.Wants(m.Rollout.Status) {
			continue
		}
		if _, ok := d.notifiers[sub.Channel]; !ok {
			log.Warn("labels ask for "+sub.Channel+" but it is not configured", "channel", sub.Channel)
			continue
		}
		d.queueTargets(log, sub, m, queued)
	}
}
