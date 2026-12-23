package domain

import (
	"testing"
	"time"
)

var r0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func degraded(changes ...Change) Rollout {
	return Rollout{Project: "shop", Started: r0, Status: StatusDegraded, Changes: changes}
}

func TestRecoverable(t *testing.T) {
	paused := Change{Service: "api", Swarm: true, Phase: PhaseFailed, Paused: true}
	exited := Change{Service: "web", Phase: PhaseFailed, Detail: "exited with code 1"}
	ready := Change{Service: "db", Phase: PhaseReady}
	waiting := Change{Service: "db", Phase: PhaseStarting}
	job := Change{Service: "migrate", Swarm: true, Phase: PhaseFailed, Paused: true, Detail: DetailFinishedEarly}
	tests := []struct {
		name string
		r    Rollout
		want bool
	}{
		{"paused", degraded(paused, ready), true},
		{"another failure", degraded(paused, exited), false},
		{"paused next to a finished job", degraded(job, paused), true},
		{"only a finished job", degraded(job, ready), false},
		{"timed out", degraded(waiting), false},
		{"healthy", Rollout{Status: StatusHealthy, Changes: []Change{paused}}, false},
	}
	for _, tt := range tests {
		if got := tt.r.Recoverable(); got != tt.want {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}

func TestRecover(t *testing.T) {
	settle := 30 * time.Second
	tests := []struct {
		name    string
		running time.Time
		want    bool
	}{
		{"not running", time.Time{}, false},
		{"settling", r0.Add(50 * time.Second), false},
		{"settled", r0.Add(30 * time.Second), true},
	}
	for _, tt := range tests {
		r := degraded(Change{Service: "api", Phase: PhaseFailed, Paused: true, RunningSince: tt.running})
		got := r.Recover(r0.Add(time.Minute), settle)
		if got != tt.want || (got && (r.Status != StatusHealthy || !r.Recovered || r.Changes[0].Phase != PhaseReady)) {
			t.Errorf("%s: got %v, %+v", tt.name, got, r)
		}
	}
}

func TestRecoverPastFinishedJob(t *testing.T) {
	job := Change{Service: "migrate", Phase: PhaseFailed, Paused: true, Detail: DetailFinishedEarly}
	web := Change{Service: "web", Phase: PhaseFailed, Paused: true, RunningSince: r0}
	r := degraded(job, web)
	if !r.Recover(r0.Add(time.Minute), 30*time.Second) {
		t.Fatalf("finished job held back recovery: %+v", r)
	}
	if r.Changes[0].Phase != PhaseFailed || r.Changes[1].Phase != PhaseReady {
		t.Errorf("phases: %+v", r.Changes)
	}
}

func TestWantsRollout(t *testing.T) {
	onDegraded := Subscription{On: []Status{StatusDegraded}}
	r := Rollout{Status: StatusHealthy}
	if onDegraded.WantsRollout(&r) {
		t.Error("plain healthy went to a degraded-only subscription")
	}
	r.Recovered = true
	if !onDegraded.WantsRollout(&r) {
		t.Error("recovery skipped a degraded-only subscription")
	}
}
