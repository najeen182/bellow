package tracker

import (
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func newTracker(got *[]domain.Rollout) *Tracker {
	opts := Options{
		Timing:        domain.Timing{Settle: 30 * time.Second, Deadline: 10 * time.Minute},
		AnnounceAfter: 10 * time.Second,
	}
	tr := New(opts, func(r domain.Rollout) { *got = append(*got, r) })
	tr.Baseline([]domain.Container{web("old", "nginx:1.27.4", "sha-old", false)})
	return tr
}

func web(id, image, imageID string, health bool) domain.Container {
	return domain.Container{ID: id, Project: "shop", Service: "web", Image: image, ImageID: imageID, ConfigHash: "h1", HasHealthcheck: health}
}

func at(seconds int) time.Time { return t0.Add(time.Duration(seconds) * time.Second) }

func TestHealthyRollout(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", true), Time: at(0)})
	tr.Handle(Event{Action: ActionStart, Container: web("new", "", "", true), Time: at(1)})
	tr.Tick(at(15))
	tr.Handle(Event{Action: ActionHealthy, Container: web("new", "", "", true), Time: at(20)})

	if len(got) != 2 {
		t.Fatalf("got %d notices, want progressing then healthy: %+v", len(got), got)
	}
	if got[0].Status != domain.StatusProgressing || got[1].Status != domain.StatusHealthy {
		t.Errorf("statuses %s, %s", got[0].Status, got[1].Status)
	}
	c := got[1].Changes[0]
	if c.From != "nginx:1.27.4" || c.To != "nginx:1.27.5" || got[1].Duration(at(99)) != 20*time.Second {
		t.Errorf("unexpected result %+v", got[1])
	}
}

func TestQuickRolloutSendsOnlyResult(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", true), Time: at(0)})
	tr.Handle(Event{Action: ActionHealthy, Container: web("new", "", "", true), Time: at(3)})
	if len(got) != 1 || got[0].Status != domain.StatusHealthy {
		t.Errorf("want one healthy notice, got %+v", got)
	}
}

func TestCrashIsDegraded(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", false), Time: at(0)})
	tr.Handle(Event{Action: ActionStart, Container: web("new", "", "", false), Time: at(1)})
	tr.Handle(Event{Action: ActionDie, Container: web("new", "", "", false), ExitCode: 1, Time: at(2)})
	if len(got) != 1 || got[0].Status != domain.StatusDegraded || got[0].Reason != "web exited with code 1" {
		t.Errorf("want degraded, got %+v", got)
	}
}

func TestUnchangedRecreateIsIgnored(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("again", "nginx:1.27.4", "sha-old", false), Time: at(0)})
	tr.Tick(at(3600))
	if len(got) != 0 {
		t.Errorf("unchanged recreate reported: %+v", got)
	}
}

func TestOldContainerDyingIsIgnored(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("new", "nginx:1.27.5", "sha-new", true), Time: at(0)})
	tr.Handle(Event{Action: ActionDie, Container: web("old", "", "", false), ExitCode: 137, Time: at(1)})
	tr.Handle(Event{Action: ActionHealthy, Container: web("new", "", "", true), Time: at(5)})
	if len(got) != 1 || got[0].Status != domain.StatusHealthy {
		t.Errorf("want healthy, got %+v", got)
	}
}
