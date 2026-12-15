package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// updateStarted opens or extends a rollout when Swarm starts updating a
// service. Swarm rolls the tasks itself and says when it is done, so the
// change waits for that instead of watching containers.
func (t *Tracker) updateStarted(e Event) {
	c, from := e.Container, e.Previous
	if from == "" {
		from = t.seen[c.Key()].Image
	}
	t.seen[c.Key()] = c
	change := t.change(c, from, e.Time)
	change.To, change.ContainerID, change.Container = c.Image, c.ID, c.Name
	change.Swarm, change.Redeploy = true, from == c.Image
	change.HasHealthcheck, change.RunningSince = false, time.Time{}
	change.Phase, change.Detail, change.Paused = domain.PhaseStarting, "", false
}

// change returns the project's open rollout entry for c's service, opening
// the rollout and the entry as needed. from is only used for a new entry.
func (t *Tracker) change(c domain.Container, from string, at time.Time) *domain.Change {
	r, ok := t.active[c.Project]
	if !ok {
		delete(t.recovering, c.Project) // a new rollout supersedes it
		r = &domain.Rollout{Project: c.Project, Started: at, Status: domain.StatusProgressing}
		t.active[c.Project] = r
	}
	if change := r.Change(c.Service); change != nil {
		return change
	}
	r.Changes = append(r.Changes, domain.Change{Service: c.Service, From: from})
	return &r.Changes[len(r.Changes)-1]
}
