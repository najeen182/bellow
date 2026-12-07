package tracker

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestRedeployIsReported(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tmp := web("again", "nginx:1.27.4", "sha-old", false)
	tmp.Name = "0123456789ab_shop-web-1"
	tr.Handle(Event{Action: ActionCreate, Container: tmp, Time: at(0)})
	started := web("again", "", "", false)
	started.Name = "shop-web-1"
	tr.Handle(Event{Action: ActionStart, Container: started, Time: at(1)})
	tr.Tick(at(40))
	if len(got) != 1 || got[0].Status != domain.StatusHealthy {
		t.Fatalf("want healthy, got %+v", got)
	}
	if c := got[0].Changes[0]; !c.Redeploy || c.Container != "shop-web-1" {
		t.Errorf("unexpected change %+v", c)
	}
}

func TestReplayedCreateIsIgnored(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	tr.Handle(Event{Action: ActionCreate, Container: web("old", "nginx:1.27.4", "sha-old", false), Time: at(0)})
	tr.Tick(at(3600))
	if len(got) != 0 {
		t.Errorf("replayed create reported: %+v", got)
	}
}
