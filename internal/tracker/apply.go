package tracker

import (
	"fmt"

	"github.com/najeen182/bellow/internal/domain"
)

// detailUnhealthy is shown when a container's health check fails.
const detailUnhealthy = "health check failing"

// created opens or extends a rollout when a service comes up with a
// different image or definition. Recreating it unchanged is ignored.
func (t *Tracker) created(e Event) {
	c := e.Container
	prev, known := t.seen[c.Key()]
	t.seen[c.Key()] = c
	if known && prev.SameDeploy(c) {
		return
	}

	r, ok := t.active[c.Project]
	if !ok {
		r = &domain.Rollout{Project: c.Project, Started: e.Time, Status: domain.StatusProgressing}
		t.active[c.Project] = r
	}
	change := r.Change(c.Service)
	if change == nil {
		r.Changes = append(r.Changes, domain.Change{Service: c.Service, From: prev.Image})
		change = &r.Changes[len(r.Changes)-1]
	}
	change.To, change.ContainerID, change.Container, change.HasHealthcheck = c.Image, c.ID, c.Name, c.HasHealthcheck
	change.Phase, change.Detail = domain.PhaseStarting, ""
}

// apply moves a change along after an event for its container.
func apply(change *domain.Change, e Event) {
	switch e.Action {
	case ActionStart:
		if change.Phase == domain.PhaseStarting {
			change.RunningSince = e.Time
		}
	case ActionHealthy:
		if change.Phase == domain.PhaseStarting {
			change.Phase = domain.PhaseReady
		}
	case ActionUnhealthy:
		change.Phase, change.Detail = domain.PhaseFailed, detailUnhealthy
	case ActionDie:
		died(change, e.ExitCode)
	}
}

// died treats a clean exit as a finished one-off job and anything else as
// a failure.
func died(change *domain.Change, code int) {
	if change.Phase == domain.PhaseFailed {
		return
	}
	if code == 0 && !change.HasHealthcheck {
		change.Phase = domain.PhaseReady
		return
	}
	change.Phase, change.Detail = domain.PhaseFailed, fmt.Sprintf("exited with code %d", code)
}
