package domain

import "time"

// Recoverable reports whether a degraded rollout may still come good: it
// failed only because Swarm paused updates, which leaves the new version
// in place for Swarm to restart.
func (r *Rollout) Recoverable() bool {
	if r.Status != StatusDegraded || r.TimedOut() {
		return false
	}
	for _, c := range r.Changes {
		if c.Phase == PhaseFailed && !c.Paused {
			return false
		}
	}
	return true
}

// Recover marks the rollout healthy once every paused service has run its
// new version for settle, and reports whether it did.
func (r *Rollout) Recover(now time.Time, settle time.Duration) bool {
	for _, c := range r.Changes {
		if c.Paused && (c.RunningSince.IsZero() || now.Sub(c.RunningSince) < settle) {
			return false
		}
	}
	for i := range r.Changes {
		if c := &r.Changes[i]; c.Paused {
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
