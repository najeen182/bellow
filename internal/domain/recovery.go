package domain

import "time"

// WaitsToRecover reports whether c paused a Swarm update and may still
// come up. A task that finished with exit 0 is a one-off job that never
// keeps running, so it must not hold back the services that do recover.
func (c Change) WaitsToRecover() bool {
	return c.Paused && c.Detail != DetailFinishedEarly
}

// Recoverable reports whether a degraded rollout may still come good: it
// failed only because Swarm paused updates, which leaves the new version
// in place for Swarm to restart, and at least one service can still do so.
func (r *Rollout) Recoverable() bool {
	if r.Status != StatusDegraded || r.TimedOut() {
		return false
	}
	waiting := false
	for _, c := range r.Changes {
		if c.Phase == PhaseFailed && !c.Paused {
			return false
		}
		waiting = waiting || c.WaitsToRecover()
	}
	return waiting
}

// Recover marks the rollout healthy once every service waiting to recover
// has run its new version for settle, and reports whether it did. A job
// that finished early keeps its failure, so the message still shows it.
func (r *Rollout) Recover(now time.Time, settle time.Duration) bool {
	for _, c := range r.Changes {
		if c.WaitsToRecover() && (c.RunningSince.IsZero() || now.Sub(c.RunningSince) < settle) {
			return false
		}
	}
	for i := range r.Changes {
		if c := &r.Changes[i]; c.WaitsToRecover() {
			c.Phase, c.Detail, c.Paused = PhaseReady, "", false
		}
	}
	r.Status, r.Reason, r.Recovered, r.Finished = StatusHealthy, "", true, now
	return true
}

// WantsRollout reports whether s asks for r. A recovery also goes to those
// who only asked for degraded, since they heard about the failure.
func (s Subscription) WantsRollout(r *Rollout) bool {
	return s.Wants(r.Status) || (r.Recovered && s.Wants(StatusDegraded))
}
