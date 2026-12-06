package domain

// TimedOut reports whether a degraded rollout hit its deadline rather than
// having a service fail.
func (r *Rollout) TimedOut() bool {
	if r.Status != StatusDegraded {
		return false
	}
	for _, c := range r.Changes {
		if c.Phase == PhaseFailed {
			return false
		}
	}
	return true
}

// Ready counts the services that are ready.
func (r *Rollout) Ready() int {
	n := 0
	for _, c := range r.Changes {
		if c.Phase == PhaseReady {
			n++
		}
	}
	return n
}
