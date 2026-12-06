// Package notify sends rollout updates to people: Slack and email for now.
package notify

import (
	"context"
	"path"
	"slices"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// Message is one rollout update for one server.
type Message struct {
	Server  string
	Rollout domain.Rollout
	// At is when the update was made; it times rollouts still in progress.
	At time.Time
}

// Notifier delivers a message to one channel.
type Notifier interface {
	Send(ctx context.Context, m Message) error
}

// Route sends the messages a notifier wants to it.
type Route struct {
	Name     string
	Notifier Notifier
	// On lists the statuses to send. Empty means all.
	On []domain.Status
	// Projects are glob patterns like "cms-*". Empty means all.
	Projects []string
}

// Wants reports whether m should go to this route.
func (r Route) Wants(m Message) bool {
	if len(r.On) > 0 && !slices.Contains(r.On, m.Rollout.Status) {
		return false
	}
	return MatchAny(r.Projects, m.Rollout.Project, true)
}

// MatchAny reports whether name matches one of patterns, or empty when
// there are none. Patterns are checked when the config loads.
func MatchAny(patterns []string, name string, empty bool) bool {
	if len(patterns) == 0 {
		return empty
	}
	for _, p := range patterns {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}
