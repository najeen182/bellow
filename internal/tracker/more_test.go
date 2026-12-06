package tracker

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestDeadline(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", true), Time: at(0)})
	tr.Handle(Event{Action: ActionStart, Container: web("new", "", "", true), Time: at(1)})
	tr.Tick(at(601))
	last := got[len(got)-1]
	if last.Status != domain.StatusDegraded || last.Reason != "not ready after 10m0s: web" {
		t.Errorf("want deadline degraded, got %+v", last)
	}
}

func TestConfigOnlyChangeAndNewService(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	changed := web("new", "nginx:1.27.4", "sha-old", false)
	changed.ConfigHash = "h2"
	worker := domain.Container{ID: "w1", Project: "shop", Service: "worker", Image: "app:1"}
	tr.Handle(Event{Action: ActionCreate, Container: changed, Time: at(0)})
	tr.Handle(Event{Action: ActionCreate, Container: worker, Time: at(1)})
	tr.Handle(Event{Action: ActionDie, Container: worker, Time: at(2)})
	tr.Handle(Event{Action: ActionStart, Container: changed, Time: at(2)})
	tr.Tick(at(40))

	if len(got) != 1 {
		t.Fatalf("want only the result, got %+v", got)
	}
	r := got[0]
	if r.Status != domain.StatusHealthy || len(r.Changes) != 2 {
		t.Fatalf("want one healthy rollout with both services, got %+v", r)
	}
	if r.Changes[0].From != r.Changes[0].To || r.Changes[1].From != "" {
		t.Errorf("changes %+v", r.Changes)
	}
}

func TestWatchFilter(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.opts.Watch = func(project string) bool { return project != "shop" }
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", false), Time: at(0)})
	tr.Tick(at(3600))
	if len(got) != 0 {
		t.Errorf("filtered project reported: %+v", got)
	}
}
