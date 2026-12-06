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

func TestRolloutCarriesProjectLabels(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	db := domain.Container{ID: "db", Project: "shop", Service: "db", Labels: map[string]string{
		domain.LabelEnabled: "true", "bellow.slack": "deploys",
	}}
	tr.Baseline([]domain.Container{db})
	newWeb := web("new", "nginx:1.27.5", "sha-new", true)
	newWeb.Labels = map[string]string{"bellow.slack": "web-team"}
	tr.Handle(Event{Action: ActionCreate, Container: newWeb, Time: at(0)})
	tr.Handle(Event{Action: ActionHealthy, Container: newWeb, Time: at(2)})

	if len(got[0].LabelSets) != 2 {
		t.Fatalf("label sets %v", got[0].LabelSets)
	}
	subs, _ := domain.Subscriptions(got[0].LabelSets...)
	if len(subs) != 2 {
		t.Errorf("want subscriptions from db and web, got %+v", subs)
	}
}

// A service without a health check is shown as ready once it has settled,
// not left at starting in the healthy message.
func TestSettledServiceShowsReady(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", false), Time: at(0)})
	tr.Handle(Event{Action: ActionStart, Container: web("new", "", "", false), Time: at(1)})
	tr.Tick(at(15))
	tr.Tick(at(31))

	if len(got) != 2 || got[0].Changes[0].Phase != domain.PhaseStarting {
		t.Fatalf("want progressing with starting first, got %+v", got)
	}
	if last := got[1]; last.Status != domain.StatusHealthy || last.Changes[0].Phase != domain.PhaseReady {
		t.Errorf("healthy rollout shows %s", last.Changes[0].Phase)
	}
}
