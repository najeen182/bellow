package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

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
			t.watchRecovery(r)
			continue
		}
		if !r.Announced && now.Sub(r.Started) >= t.opts.AnnounceAfter {
			r.Announced, r.Reason = true, reason
			t.publish(r)
		}
	}
	t.tickRecovering(now)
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
