package config

import (
	"errors"
	"time"

	"github.com/najeen182/bellow/internal/notify"
)

// Rate limit defaults, documented in the README. A rollout usually sends a
// progressing message and a result, which count once.
const (
	DefaultRatePerTarget = 10
	DefaultRateWindow    = time.Hour
)

// RateLimit caps the rollouts each Slack channel or email address hears
// about, since labels decide where messages go.
type RateLimit struct {
	PerTarget int           `yaml:"per_target"`
	Window    time.Duration `yaml:"window"`
}

func (r *RateLimit) applyDefaults() {
	setDuration(&r.Window, DefaultRateWindow)
	if r.PerTarget == 0 {
		r.PerTarget = DefaultRatePerTarget
	}
}

func (r RateLimit) validate() error {
	if r.PerTarget < 0 || r.Window < 0 {
		return errors.New("rate_limit: per_target and window must not be negative")
	}
	return nil
}

// Limit is the rate limit as the notifiers take it.
func (r RateLimit) Limit() notify.Limit {
	return notify.Limit{PerTarget: r.PerTarget, Window: r.Window}
}
