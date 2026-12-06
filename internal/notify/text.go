package notify

import (
	"fmt"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

// maxField caps any one value taken from Docker, which bellow does not
// control, so a silly label cannot blow up a message.
const maxField = 200

// Headline is the one-line summary of m, without formatting.
func Headline(m Message) string {
	r := m.Rollout
	project, server := clip(r.Project), clip(m.Server)
	switch r.Status {
	case domain.StatusHealthy:
		return fmt.Sprintf("%s deployed on %s in %s", project, server, r.Duration(m.At))
	case domain.StatusDegraded:
		return fmt.Sprintf("%s is degraded on %s: %s", project, server, clip(r.Reason))
	default:
		return fmt.Sprintf("%s is deploying on %s", project, server)
	}
}

// ChangeLines describes each service of the rollout, one line each.
func ChangeLines(r domain.Rollout) []string {
	lines := make([]string, 0, len(r.Changes))
	for _, c := range r.Changes {
		lines = append(lines, fmt.Sprintf("%s: %s (%s)", clip(c.Service), imageChange(c), phase(c)))
	}
	return lines
}

func imageChange(c domain.Change) string {
	to := clip(domain.ShortImage(c.To))
	switch c.From {
	case "":
		return "new, " + to
	case c.To:
		return to + ", config changed"
	default:
		return clip(domain.ShortImage(c.From)) + " → " + to
	}
}

func phase(c domain.Change) string {
	if c.Phase == domain.PhaseFailed {
		return clip(c.Detail)
	}
	return string(c.Phase)
}

// clip shortens s to maxField runes and drops control characters, which
// have no business in a notification and could break email headers.
func clip(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if runes := []rune(s); len(runes) > maxField {
		return string(runes[:maxField]) + "…"
	}
	return s
}
