// Package notify sends rollout updates to the channels a project's labels
// ask for: Slack channels, email addresses and webhooks.
package notify

import (
	"context"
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

// Notifier delivers a message to one target: a Slack channel, an email
// address or a webhook name. It is called again for the same message and
// target if it fails.
type Notifier interface {
	Send(ctx context.Context, m Message, target string) error
}
