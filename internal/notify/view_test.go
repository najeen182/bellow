package notify

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestHeadline(t *testing.T) {
	for status, want := range map[domain.Status]string{
		domain.StatusProgressing: "Deploying shop · prod-1 · running 42s · 1 of 2 ready",
		domain.StatusHealthy:     "Deployed shop · prod-1 · took 42s · 2 services",
		domain.StatusDegraded:    "Degraded: shop · prod-1 · after 42s · api exited with code 1",
	} {
		if got := Headline(sample(status)); got != want {
			t.Errorf("%s: got %q, want %q", status, got, want)
		}
	}
}

func TestRecoveredHeadline(t *testing.T) {
	m := sample(domain.StatusHealthy)
	m.Rollout.Recovered = true
	if got, want := Headline(m), "Recovered shop · prod-1 · took 42s · 2 services"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if p := newWebhookPayload(m); !p.Recovered {
		t.Error("webhook payload misses recovered")
	}
}

func TestRow(t *testing.T) {
	tests := []struct {
		name   string
		change domain.Change
		want   string
		state  string
	}{
		{"same repo shows tags", domain.Change{From: "reg/a/web:1.0", To: "reg/a/web:1.1", Phase: domain.PhaseReady}, "1.0 → 1.1", "ready"},
		{"other repo shows images", domain.Change{From: "web:1.0", To: "reg/b/web:1.1", Phase: domain.PhaseReady, HasHealthcheck: true}, "web:1.0 → web:1.1", "healthy"},
		{"new service", domain.Change{To: "web:1", Phase: domain.PhaseStarting}, "new, web:1", "starting"},
		{"config only", domain.Change{From: "web:1", To: "web:1", Phase: domain.PhaseStarting, HasHealthcheck: true}, "1, config changed", "health check"},
		{"redeploy", domain.Change{From: "web:1", To: "web:1", Redeploy: true, Phase: domain.PhaseReady}, "1, redeployed", "ready"},
		{"swarm updating", domain.Change{From: "web:1", To: "web:2", Swarm: true, Phase: domain.PhaseStarting}, "1 → 2", "updating"},
		{"swarm rolled back", domain.Change{From: "web:1", To: "web:2", Swarm: true, Phase: domain.PhaseFailed, Detail: "rolled back, exited with code 3"}, "1 → 2", "rolled back"},
		{"swarm other failure", domain.Change{From: "web:1", To: "web:2", Swarm: true, Phase: domain.PhaseFailed, Detail: "update paused"}, "1 → 2", "failed"},
		{"swarm job finished", domain.Change{From: "m:1", To: "m:2", Swarm: true, Phase: domain.PhaseFailed, Detail: domain.DetailFinishedEarly}, "1 → 2", "exit 0"},
		{"exit code", domain.Change{From: "web:1", To: "web:2", Phase: domain.PhaseFailed, Detail: "exited with code 137"}, "1 → 2", "exit 137"},
		{"unhealthy", domain.Change{From: "web:1", To: "web:2", Phase: domain.PhaseFailed, Detail: "health check failing"}, "1 → 2", "unhealthy"},
	}
	for _, tt := range tests {
		r := newRow(tt.change)
		if r.change() != tt.want || r.state != tt.state {
			t.Errorf("%s: got %q / %q", tt.name, r.change(), r.state)
		}
	}
}

func TestSwarmLogsHint(t *testing.T) {
	m := sample(domain.StatusDegraded)
	m.Rollout.Changes[1].Swarm, m.Rollout.Changes[1].Container = true, "shop_api"
	if v := newView(m); v.logs != "docker service logs shop_api" {
		t.Errorf("got %q", v.logs)
	}
}

func TestViewLogsAndTimeout(t *testing.T) {
	v := newView(sample(domain.StatusDegraded))
	if v.logs != "docker logs shop-api-1" || v.timedOut || v.reason == "" {
		t.Errorf("unexpected view %+v", v)
	}
	m := sample(domain.StatusDegraded)
	m.Rollout.Changes[1].Phase = domain.PhaseStarting
	m.Rollout.Changes[1].Container = "shop-api-2"
	if v := newView(m); !v.timedOut || v.logs != "docker logs shop-api-2" {
		t.Errorf("timeout not detected: %+v", v)
	}
	if v := newView(sample(domain.StatusHealthy)); v.logs != "" || v.finished.IsZero() {
		t.Errorf("healthy view %+v", v)
	}
}
