package notify

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func sample(status domain.Status) Message {
	m := Message{Server: "prod-1", At: t0.Add(42 * time.Second), Rollout: domain.Rollout{
		Project: "shop", Status: status, Started: t0, Reason: "api exited with code 1",
		Changes: []domain.Change{
			{Service: "web", From: "registry.example.com/team/web:1.0", To: "registry.example.com/team/web:1.1", Phase: domain.PhaseReady},
			{Service: "api", From: "api:2", To: "api:2", Phase: domain.PhaseFailed, Detail: "exited with code 1", Container: "shop-api-1"},
		},
	}}
	if status != domain.StatusProgressing {
		m.Rollout.Finished = m.At
	}
	return m
}
