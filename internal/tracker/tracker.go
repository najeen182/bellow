package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// Options control when rollouts are announced and finished.
type Options struct {
	domain.Timing
	// AnnounceAfter delays the progressing notice, so quick rollouts only
	// send their result and services recreated together share one notice.
	AnnounceAfter time.Duration
}

// Emit receives a copy of a rollout whenever it is announced or finished.
type Emit func(domain.Rollout)

// Tracker follows the services of every compose project.
type Tracker struct {
	opts   Options
	emit   Emit
	seen   map[string]domain.Container
	active map[string]*domain.Rollout
}

// New returns a Tracker that reports through emit.
func New(opts Options, emit Emit) *Tracker {
	return &Tracker{
		opts:   opts,
		emit:   emit,
		seen:   map[string]domain.Container{},
		active: map[string]*domain.Rollout{},
	}
}

// Baseline records the containers that already run, so starting bellow does
// not report every service as new.
func (t *Tracker) Baseline(containers []domain.Container) {
	for _, c := range containers {
		t.seen[c.Key()] = c
	}
}

// Handle applies one event, then checks whether anything finished.
func (t *Tracker) Handle(e Event) {
	switch e.Action {
	case ActionCreate:
		t.created(e)
	case ActionUpdateStarted:
		t.updateStarted(e)
	default:
		if change := t.changeFor(e.Container); change != nil {
			apply(change, e)
		}
	}
	t.Tick(e.Time)
}

// Tick announces rollouts that have run for a while and finishes those that
// are done. Call it regularly, since settling and deadlines need no event.
func (t *Tracker) Tick(now time.Time) {
	for project, r := range t.active {
		r.Settle(now, t.opts.Settle)
		status, reason := r.Evaluate(now, t.opts.Timing)
		if status != domain.StatusProgressing {
			r.Status, r.Reason, r.Finished = status, reason, now
			delete(t.active, project)
			t.publish(r)
			continue
		}
		if !r.Announced && now.Sub(r.Started) >= t.opts.AnnounceAfter {
			r.Announced, r.Reason = true, reason
			t.publish(r)
		}
	}
}

func (t *Tracker) changeFor(c domain.Container) *domain.Change {
	r, ok := t.active[c.Project]
	if !ok {
		return nil
	}
	return r.ChangeFor(c.ID)
}

// publish emits a copy of r carrying the labels of every service in its
// project, read at the moment so a label change takes effect right away.
func (t *Tracker) publish(r *domain.Rollout) {
	r.LabelSets = r.LabelSets[:0]
	for _, c := range t.seen {
		if c.Project == r.Project && len(c.Labels) > 0 {
			r.LabelSets = append(r.LabelSets, c.Labels)
		}
	}
	t.emit(r.Clone())
}
