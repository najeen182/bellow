package domain

import (
	"fmt"
	"strings"
	"time"
)

// Timing holds the rules for when a rollout is done.
type Timing struct {
	// Settle is how long a service without a health check must keep running
	// before it counts as ready.
	Settle time.Duration
	// Deadline is how long a rollout may stay progressing before it is
	// reported as degraded.
	Deadline time.Duration
}

// Ready reports whether c has finished starting at now.
func (c *Change) Ready(now time.Time, settle time.Duration) bool {
	switch {
	case c.Phase == PhaseReady:
		return true
	case c.Phase != PhaseStarting || c.HasHealthcheck || c.RunningSince.IsZero():
		return false
	default:
		return now.Sub(c.RunningSince) >= settle
	}
}

// Settle marks every service that has finished starting at now as ready,
// so messages show the phase the status was decided on.
func (r *Rollout) Settle(now time.Time, settle time.Duration) {
	for i := range r.Changes {
		if c := &r.Changes[i]; c.Phase == PhaseStarting && c.Ready(now, settle) {
			c.Phase = PhaseReady
		}
	}
}

// Evaluate works out the rollout's status at now and, unless it is
// healthy, the reason. A failure decides the status, but the rollout only
// ends once no other service is still starting, so the message shows how
// each one ended rather than a snapshot from the moment of the failure.
func (r *Rollout) Evaluate(now time.Time, t Timing) (Status, string) {
	failed, waiting := r.outcomes(now, t.Settle)
	switch {
	case len(waiting) == 0 && len(failed) > 0:
		return StatusDegraded, strings.Join(failed, ", ")
	case len(waiting) == 0:
		return StatusHealthy, ""
	case now.Sub(r.Started) >= t.Deadline:
		notReady := fmt.Sprintf("not ready after %s: %s", FormatDuration(t.Deadline), strings.Join(waiting, ", "))
		return StatusDegraded, strings.Join(append(failed, notReady), ", ")
	default:
		return StatusProgressing, strings.Join(append(failed, "waiting for "+strings.Join(waiting, ", ")), ", ")
	}
}

// outcomes lists the services that failed, with why, and those still
// starting at now.
func (r *Rollout) outcomes(now time.Time, settle time.Duration) (failed, waiting []string) {
	for i := range r.Changes {
		c := &r.Changes[i]
		switch {
		case c.Phase == PhaseFailed:
			failed = append(failed, c.Service+" "+c.Detail)
		case !c.Ready(now, settle):
			waiting = append(waiting, c.Service)
		}
	}
	return failed, waiting
}
