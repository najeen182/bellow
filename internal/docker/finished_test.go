package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

func TestCompleteServiceWhenTaskStops(t *testing.T) {
	const exit0 = `{"Status":{"State":"complete","ContainerStatus":{"ExitCode":0}}}`
	const exit1 = `{"Status":{"State":"failed","ContainerStatus":{"ExitCode":1}}}`
	tests := []struct {
		name   string
		state  string
		task   string
		action tracker.Action
		detail string
		paused bool
	}{
		{"job finished", statePaused, exit0, tracker.ActionUpdateCompleted, "", false},
		{"job failed", statePaused, exit1, tracker.ActionUpdateFailed, "exited with code 1", true},
		{"job finished, rolled back", stateRollback, exit0, tracker.ActionUpdateFailed, "rolled back, " + domain.DetailFinishedEarly, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/services/s1" {
					_, _ = fmt.Fprintf(w, `{"ID":"s1","Spec":{"Name":"migrate"},"UpdateStatus":{"Message":%q}}`, pausedMessage)
					return
				}
				_, _ = fmt.Fprint(w, tt.task)
			}))
			t.Cleanup(srv.Close)
			c, err := New(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			e := tracker.Event{Action: tracker.ActionUpdateFailed, Container: domain.Container{ID: "s1"}, Detail: tt.state, Paused: tt.state == statePaused}
			got, found, err := c.CompleteService(context.Background(), e)
			if err != nil || !found {
				t.Fatal(found, err)
			}
			if got.Action != tt.action || got.Detail != tt.detail || got.Paused != tt.paused {
				t.Errorf("got %+v", got)
			}
		})
	}
}
