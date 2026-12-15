package notify

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// webhookVersion is bumped when the payload changes in a way receivers
// would notice.
const webhookVersion = 1

// webhookPayload is the JSON a webhook receives. Every string taken from
// Docker is clipped, the same as in Slack and email.
type webhookPayload struct {
	Version int `json:"version"`
	// ID is the same for every update of one rollout.
	ID       string        `json:"id"`
	Server   string        `json:"server"`
	Project  string        `json:"project"`
	Status   domain.Status `json:"status"`
	Summary  string        `json:"summary"`
	Reason   string        `json:"reason,omitempty"`
	TimedOut bool          `json:"timed_out"`
	// Recovered marks a healthy update for a rollout that was degraded.
	Recovered bool             `json:"recovered"`
	Started   time.Time        `json:"started"`
	Finished  time.Time        `json:"finished,omitzero"`
	Logs      string           `json:"logs,omitempty"`
	Services  []webhookService `json:"services"`
}

// webhookService is one changed service. From is empty for a new one.
type webhookService struct {
	Name     string       `json:"name"`
	From     string       `json:"from,omitempty"`
	To       string       `json:"to"`
	Phase    domain.Phase `json:"phase"`
	State    string       `json:"state"`
	Redeploy bool         `json:"redeploy"`
}

func newWebhookPayload(m Message) webhookPayload {
	v := newView(m)
	p := webhookPayload{
		Version: webhookVersion, ID: clip(m.Rollout.Key()), Server: clip(m.Server),
		Project: clip(m.Rollout.Project), Status: v.status, Summary: Headline(m),
		Reason: v.reason, TimedOut: v.timedOut, Recovered: m.Rollout.Recovered, Started: v.started, Finished: v.finished,
		Logs: v.logs, Services: make([]webhookService, 0, len(m.Rollout.Changes)),
	}
	for _, c := range m.Rollout.Changes {
		p.Services = append(p.Services, webhookService{
			Name: clip(c.Service), From: clip(c.From), To: clip(c.To),
			Phase: c.Phase, State: state(c), Redeploy: c.Redeploy,
		})
	}
	return p
}
