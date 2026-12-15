package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

const pausedServiceJSON = `{"ID":"s1","Spec":{"Name":"shop_api","TaskTemplate":{"ContainerSpec":{"Image":"api:2@sha256:aaa"},"ForceUpdate":1}}}`

func task(image string, force int, state string) string {
	return fmt.Sprintf(`{"Spec":{"ContainerSpec":{"Image":%q},"ForceUpdate":%d},"Status":{"State":%q}}`, image, force, state)
}

func TestTasksRunning(t *testing.T) {
	tests := []struct {
		name  string
		tasks string
		want  bool
	}{
		{"all on new spec", "[" + task("api:2@sha256:aaa", 1, "running") + "]", true},
		{"one still starting", "[" + task("api:2@sha256:aaa", 1, "running") + "," + task("api:2@sha256:aaa", 1, "starting") + "]", false},
		{"old image", "[" + task("api:1@sha256:bbb", 1, "running") + "]", false},
		{"before forced redeploy", "[" + task("api:2@sha256:aaa", 0, "running") + "]", false},
		{"none", "[]", false},
	}
	for _, tt := range tests {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/services/s1":
				_, _ = fmt.Fprint(w, pausedServiceJSON)
			case tasksPath:
				_, _ = fmt.Fprint(w, tt.tasks)
			default:
				http.NotFound(w, r)
			}
		}))
		c, err := New(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.TasksRunning(context.Background(), domain.Container{ID: "s1", Name: "shop_api"})
		if err != nil || got != tt.want {
			t.Errorf("%s: got %v, %v", tt.name, got, err)
		}
		srv.Close()
	}
}
