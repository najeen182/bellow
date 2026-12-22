// Package domain holds the types bellow reasons about and the rules that
// decide a rollout's status. It does no I/O.
package domain

// Status is where a rollout stands, named after Argo CD's health states.
type Status string

// Rollout statuses.
const (
	StatusProgressing Status = "progressing"
	StatusHealthy     Status = "healthy"
	StatusDegraded    Status = "degraded"
)

// Statuses lists every status, in the order they normally happen.
var Statuses = []Status{StatusProgressing, StatusHealthy, StatusDegraded}

// Phase is where one service of a rollout stands.
type Phase string

// Service phases.
const (
	PhaseStarting Phase = "starting"
	PhaseReady    Phase = "ready"
	PhaseFailed   Phase = "failed"
)

// DetailFinishedEarly says that a Swarm service's task exited 0 during its
// update. Swarm counts any task that stops then as a failure, which is what
// a one-off job such as a migration does. It is only shown when that rolled
// the update back; a paused one leaves the job done and counts as ready.
const DetailFinishedEarly = "finished with exit 0 during the update; run it as a Swarm job (deploy.mode: replicated-job)"
