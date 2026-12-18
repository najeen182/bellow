package notify

import (
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	exitPrefix      = "exited with code "
	rolledBack      = "rolled back"
	detailUnhealthy = "health check failing"
)

// row is one service: what it moved from and to, and how it is doing.
// from is empty for a new service and equal to to when only the
// definition changed.
type row struct {
	service string
	from    string
	to      string
	phase   domain.Phase
	state   string
	// redeploy marks a service recreated without changes.
	redeploy bool
}

func newRow(c domain.Change) row {
	from, to := versions(c.From, c.To)
	return row{service: clip(c.Service), from: from, to: to, phase: c.Phase, state: state(c), redeploy: c.Redeploy}
}

// versions shows only the tags when the repository stays the same, which
// is the usual case and what people scan for.
func versions(from, to string) (string, string) {
	fromRepo, fromTag := domain.SplitImage(from)
	toRepo, toTag := domain.SplitImage(to)
	if from == "" || fromRepo != toRepo || fromTag == "" || toTag == "" {
		return clip(domain.ShortImage(from)), clip(domain.ShortImage(to))
	}
	return clip(fromTag), clip(toTag)
}

// state is the short word shown next to a service.
func state(c domain.Change) string {
	switch c.Phase {
	case domain.PhaseReady:
		if c.HasHealthcheck {
			return "healthy"
		}
		return "ready"
	case domain.PhaseFailed:
		return failedState(c.Detail)
	default:
		if c.Swarm {
			return "updating"
		}
		if c.HasHealthcheck {
			return "health check"
		}
		return "starting"
	}
}

// failedState shortens why a service failed: "exit 1", "exit 0",
// "unhealthy", "rolled back", or "failed" for anything else Swarm reports.
func failedState(detail string) string {
	switch {
	case strings.HasPrefix(detail, rolledBack):
		return rolledBack
	case strings.HasPrefix(detail, exitPrefix):
		return "exit " + strings.TrimPrefix(detail, exitPrefix)
	case detail == detailUnhealthy:
		return "unhealthy"
	case detail == domain.DetailFinishedEarly:
		return "exit 0"
	default:
		return "failed"
	}
}

// change describes the version move in plain words.
func (r row) change() string {
	if r.redeploy {
		return r.to + ", redeployed"
	}
	switch r.from {
	case "":
		return "new, " + r.to
	case r.to:
		return r.to + ", config changed"
	default:
		return r.from + " → " + r.to
	}
}
