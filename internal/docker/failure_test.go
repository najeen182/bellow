package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

const pausedMessage = "update paused due to failure or early termination of task 3jsqecq78vtqrb5f892jcs3lc"

func TestFailure(t *testing.T) {
	tests := []struct {
		name    string
		message string
		task    string // empty: the proxy blocks /tasks
		want    string
	}{
		{"exit code", pausedMessage, `{"Status":{"State":"failed","Err":"task: non-zero exit (3)","ContainerStatus":{"ExitCode":3}}}`, "exited with code 3"},
		{"error without exit code", pausedMessage, `{"Status":{"State":"rejected","Err":"task: no suitable node"}}`, "no suitable node"},
		{"never started", pausedMessage, `{"Status":{"State":"failed","Err":"starting container failed: secret not found: db_password","ContainerStatus":{"ExitCode":128}}}`, "starting container failed: secret not found: db_password"},
		{"job finished", pausedMessage, `{"Status":{"State":"complete","ContainerStatus":{"ExitCode":0}}}`, domain.DetailFinishedEarly},
		{"still running", pausedMessage, `{"Status":{"State":"running"}}`, pausedMessage},
		{"task can't be read", pausedMessage, "", pausedMessage},
		{"no task named", "update paused", `{}`, "update paused"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.task == "" || r.URL.Path != "/tasks/3jsqecq78vtqrb5f892jcs3lc" {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
				_, _ = fmt.Fprint(w, tt.task)
			}))
			t.Cleanup(srv.Close)
			c, err := New(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.failure(context.Background(), tt.message); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
