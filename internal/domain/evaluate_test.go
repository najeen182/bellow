package domain

import (
	"testing"
	"time"
)

var (
	t0     = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	timing = Timing{Settle: 30 * time.Second, Deadline: 10 * time.Minute}
)

func TestEvaluate(t *testing.T) {
	running := t0.Add(time.Second)
	tests := []struct {
		name    string
		changes []Change
		at      time.Duration
		want    Status
		reason  string
	}{
		{"health check passed", []Change{{Service: "web", Phase: PhaseReady}}, time.Second, StatusHealthy, ""},
		{"no health check, settled", []Change{{Service: "web", Phase: PhaseStarting, RunningSince: running}}, time.Minute, StatusHealthy, ""},
		{"no health check, still settling", []Change{{Service: "web", Phase: PhaseStarting, RunningSince: running}}, 10 * time.Second, StatusProgressing, "waiting for web"},
		{"waiting on health check", []Change{{Service: "web", Phase: PhaseStarting, HasHealthcheck: true, RunningSince: running}}, time.Minute, StatusProgressing, "waiting for web"},
		{"one failed", []Change{
			{Service: "web", Phase: PhaseReady},
			{Service: "api", Phase: PhaseFailed, Detail: "exited with code 1"},
		}, time.Second, StatusDegraded, "api exited with code 1"},
		{"one failed, another still starting", []Change{
			{Service: "web", Phase: PhaseStarting, Swarm: true},
			{Service: "api", Phase: PhaseFailed, Detail: "exited with code 1"},
		}, time.Second, StatusProgressing, "api exited with code 1, waiting for web"},
		{"one failed, another past the deadline", []Change{
			{Service: "web", Phase: PhaseStarting, Swarm: true},
			{Service: "api", Phase: PhaseFailed, Detail: "exited with code 1"},
		}, 11 * time.Minute, StatusDegraded, "api exited with code 1, not ready after 10m: web"},
		{"deadline passed", []Change{{Service: "web", Phase: PhaseStarting, HasHealthcheck: true}}, 11 * time.Minute, StatusDegraded, "not ready after 10m: web"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Rollout{Started: t0, Changes: tt.changes}
			got, reason := r.Evaluate(t0.Add(tt.at), timing)
			if got != tt.want || reason != tt.reason {
				t.Errorf("got (%s, %q), want (%s, %q)", got, reason, tt.want, tt.reason)
			}
		})
	}
}

func TestCloneSharesNothing(t *testing.T) {
	r := Rollout{Changes: []Change{{Service: "web"}}}
	c := r.Clone()
	c.Changes[0].Service = "changed"
	if r.Changes[0].Service != "web" {
		t.Error("clone changed the original")
	}
}

func TestTimedOutAndReady(t *testing.T) {
	r := Rollout{Status: StatusDegraded, Changes: []Change{{Phase: PhaseReady}, {Phase: PhaseStarting}}}
	if !r.TimedOut() || r.Ready() != 1 {
		t.Errorf("timed out %v, ready %d", r.TimedOut(), r.Ready())
	}
	r.Changes[1].Phase = PhaseFailed
	if r.TimedOut() {
		t.Error("a failed service is not a timeout")
	}
}
