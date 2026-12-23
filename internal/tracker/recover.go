package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// watchRecovery keeps a degraded rollout that Swarm only paused, so it can
// be reported once the service comes up after all.
func (t *Tracker) watchRecovery(r *domain.Rollout) {
	if r.Recoverable() {
		t.recovering[r.Project] = r
	}
}

// Paused lists the services of rollouts waiting to recover, for the caller
// to check their tasks and report back with ActionTasksRunning or
// ActionTasksDown.
func (t *Tracker) Paused() []domain.Container {
	var out []domain.Container
	for _, r := range t.recovering {
		for _, c := range r.Changes {
			if c.WaitsToRecover() {
				out = append(out, domain.Container{
					ID: c.ContainerID, Name: c.Container, Project: r.Project,
					Service: c.Service, Image: c.To, Swarm: true,
				})
			}
		}
	}
	return out
}

// tasksChecked records whether a paused service runs its new version. It
// counts as running from the first check that found it so.
func (t *Tracker) tasksChecked(e Event) {
	r, ok := t.recovering[e.Container.Project]
	if !ok {
		return
	}
	change := r.ChangeFor(e.Container.ID)
	switch {
	case change == nil || !change.WaitsToRecover():
	case e.Action == ActionTasksDown:
		change.RunningSince = time.Time{}
	case change.RunningSince.IsZero():
		change.RunningSince = e.Time
	}
}

// tickRecovering reports rollouts that recovered and gives up on those
// still down a deadline after they failed.
func (t *Tracker) tickRecovering(now time.Time) {
	for project, r := range t.recovering {
		switch {
		case r.Recover(now, t.opts.Settle):
			delete(t.recovering, project)
			t.publish(r)
		case now.Sub(r.Finished) >= t.opts.Deadline:
			delete(t.recovering, project)
		}
	}
}
