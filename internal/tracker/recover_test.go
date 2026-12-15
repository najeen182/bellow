package tracker

import (
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

// pausedRollout runs an api update that Swarm pauses at 4s.
func pausedRollout(got *[]domain.Rollout) (*Tracker, domain.Container) {
	tr := newTracker(got)
	api := service("api", "api:2")
	tr.Handle(Event{Action: ActionUpdateStarted, Container: api, Previous: "api:1", Time: at(0)})
	tr.Handle(Event{Action: ActionUpdateFailed, Container: api, Detail: "exited with code 128", Paused: true, Time: at(4)})
	return tr, api
}

func TestPausedUpdateRecovers(t *testing.T) {
	var got []domain.Rollout
	tr, api := pausedRollout(&got)
	if len(tr.Paused()) != 1 || tr.Paused()[0].Image != "api:2" {
		t.Fatalf("paused %+v", tr.Paused())
	}
	tr.Handle(Event{Action: ActionTasksRunning, Container: api, Time: at(10)})
	tr.Handle(Event{Action: ActionTasksDown, Container: api, Time: at(20)})
	tr.Handle(Event{Action: ActionTasksRunning, Container: api, Time: at(30)})
	tr.Handle(Event{Action: ActionTasksRunning, Container: api, Time: at(50)})
	if len(got) != 1 {
		t.Fatalf("recovered before settling: %+v", got)
	}
	tr.Tick(at(60))
	if len(got) != 2 || got[1].Status != domain.StatusHealthy || !got[1].Recovered || got[1].Key() != got[0].Key() {
		t.Fatalf("got %+v", got)
	}
	if len(tr.Paused()) != 0 {
		t.Errorf("still watching %+v", tr.Paused())
	}
}

func TestPausedUpdateGivesUp(t *testing.T) {
	tests := []struct {
		name string
		next Event
	}{
		{"deadline", Event{Action: ActionTasksDown, Time: at(4 + 600)}},
		{"new rollout", Event{Action: ActionUpdateStarted, Time: at(30)}},
	}
	for _, tt := range tests {
		var got []domain.Rollout
		tr, api := pausedRollout(&got)
		tt.next.Container = api
		tr.Handle(tt.next)
		if len(tr.Paused()) != 0 || len(got) != 1 {
			t.Errorf("%s: paused %+v, got %+v", tt.name, tr.Paused(), got)
		}
	}
}

func TestRolledBackUpdateIsNotWatched(t *testing.T) {
	var got []domain.Rollout
	tr := newTracker(&got)
	api := service("api", "api:2")
	tr.Handle(Event{Action: ActionUpdateStarted, Container: api, Previous: "api:1", Time: at(0)})
	tr.Handle(Event{Action: ActionUpdateFailed, Container: api, Detail: "rolled back, exited with code 3", Time: at(4)})
	if len(tr.Paused()) != 0 {
		t.Errorf("watching %+v", tr.Paused())
	}
}
