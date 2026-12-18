package tracker

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

// A stack deploy updates every service at once. When one pauses, the
// result waits for the others, so they show how they ended.
func TestFailureWaitsForOtherServices(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	migrate, web := service("migrate", "migrate:2"), service("web", "web:2")
	tr.Handle(Event{Action: ActionUpdateStarted, Container: migrate, Previous: "migrate:1", Time: at(0)})
	tr.Handle(Event{Action: ActionUpdateStarted, Container: web, Previous: "web:1", Time: at(0)})
	tr.Handle(Event{Action: ActionUpdateFailed, Container: migrate, Detail: "update paused", Paused: true, Time: at(5)})
	if len(got) != 0 {
		t.Fatalf("finished while web was updating: %+v", got)
	}
	tr.Handle(Event{Action: ActionUpdateCompleted, Container: web, Time: at(8)})
	if len(got) != 1 || got[0].Status != domain.StatusDegraded || got[0].Reason != "migrate update paused" {
		t.Fatalf("got %+v", got)
	}
	if phase := got[0].Change("web").Phase; phase != domain.PhaseReady {
		t.Errorf("web is %s, want ready", phase)
	}
	if len(tr.Paused()) != 1 {
		t.Errorf("not watching migrate for recovery: %+v", tr.Paused())
	}
}
