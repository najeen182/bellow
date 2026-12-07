package tracker

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func service(name, image string) domain.Container {
	return domain.Container{ID: "svc-" + name, Name: "shop_" + name, Project: "shop", Service: name, Image: image, Swarm: true}
}

func TestSwarmUpdate(t *testing.T) {
	tests := []struct {
		name     string
		previous string
		end      Event
		status   domain.Status
		reason   string
		redeploy bool
	}{
		{"completed", "api:1", Event{Action: ActionUpdateCompleted}, domain.StatusHealthy, "", false},
		{"forced", "api:2", Event{Action: ActionUpdateCompleted}, domain.StatusHealthy, "", true},
		{"rolled back", "api:1", Event{Action: ActionUpdateFailed, Detail: "rolled back, exited with code 3"},
			domain.StatusDegraded, "api rolled back, exited with code 3", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []domain.Rollout
			tr := newTracker(&got)
			api := service("api", "api:2")
			tr.Handle(Event{Action: ActionUpdateStarted, Container: api, Previous: tt.previous, Time: at(0)})
			tr.Tick(at(60)) // Swarm decides, so no settle: still waiting
			tt.end.Container, tt.end.Time = api, at(70)
			tr.Handle(tt.end)
			if len(got) != 2 || got[1].Status != tt.status || got[1].Reason != tt.reason {
				t.Fatalf("got %+v", got)
			}
			c := got[1].Changes[0]
			if c.From != tt.previous || c.To != "api:2" || c.Redeploy != tt.redeploy || !c.Swarm || c.Container != "shop_api" {
				t.Errorf("unexpected change %+v", c)
			}
		})
	}
}

func TestSwarmServicesOfOneStackShareARollout(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	api, worker := service("api", "api:2"), service("worker", "worker:2")
	tr.Handle(Event{Action: ActionUpdateStarted, Container: api, Previous: "api:1", Time: at(0)})
	tr.Handle(Event{Action: ActionUpdateStarted, Container: worker, Previous: "worker:1", Time: at(1)})
	tr.Handle(Event{Action: ActionUpdateCompleted, Container: api, Time: at(5)})
	if len(got) != 0 {
		t.Fatalf("finished before worker: %+v", got)
	}
	tr.Handle(Event{Action: ActionUpdateCompleted, Container: worker, Time: at(8)})
	if len(got) != 1 || len(got[0].Changes) != 2 || got[0].Status != domain.StatusHealthy {
		t.Errorf("got %+v", got)
	}
}
