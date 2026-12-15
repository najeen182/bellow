package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/najeen182/bellow/internal/tracker"
)

const serviceJSON = `{"ID":"s1","Spec":{"Name":"shop_api","Labels":{"com.docker.stack.namespace":"shop","bellow.slack":"ops"},
 "TaskTemplate":{"ContainerSpec":{"Image":"api:2@sha256:aaa","Labels":{"bellow.enabled":"true","other":"x"}}}},
 "PreviousSpec":{"Name":"shop_api","TaskTemplate":{"ContainerSpec":{"Image":"api:1@sha256:bbb"}}},
 "UpdateStatus":{"State":"rollback_started","Message":"update rolled back due to failure or early termination of task 2keck3ilbix3goff00bq6079y"}}`

func swarmDocker(t *testing.T, swarm bool) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !swarm:
			http.Error(w, "This node is not a swarm manager.", http.StatusServiceUnavailable)
		case r.URL.Path == servicesPath:
			_, _ = fmt.Fprint(w, "["+serviceJSON+"]")
		case r.URL.Path == "/services/s1":
			_, _ = fmt.Fprint(w, serviceJSON)
		case r.URL.Path == "/tasks/2keck3ilbix3goff00bq6079y":
			_, _ = fmt.Fprint(w, `{"Status":{"Err":"task: non-zero exit (3)","ContainerStatus":{"ExitCode":3}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestServices(t *testing.T) {
	list, err := swarmDocker(t, true).Services(context.Background())
	if err != nil || len(list) != 1 {
		t.Fatalf("got %+v, %v", list, err)
	}
	s := list[0]
	if s.Key() != "shop/api" || s.Image != "api:2" || !s.Swarm || len(s.Labels) != 2 || s.Labels["bellow.slack"] != "ops" {
		t.Errorf("got %+v", s)
	}
	if list, err := swarmDocker(t, false).Services(context.Background()); err != nil || list != nil {
		t.Errorf("not a swarm: got %+v, %v", list, err)
	}
}

func TestServiceEvents(t *testing.T) {
	tests := []struct {
		state  string
		action tracker.Action
		ok     bool
	}{
		{"updating", tracker.ActionUpdateStarted, true},
		{"completed", tracker.ActionUpdateCompleted, true},
		{"paused", tracker.ActionUpdateFailed, true},
		{"rollback_started", tracker.ActionUpdateFailed, true},
		{"rollback_completed", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		var raw rawEvent
		raw.Type, raw.Action, raw.Actor.ID = typeService, actionUpdate, "s1"
		raw.Actor.Attributes = map[string]string{attrName: "shop_api", attrUpdateState: tt.state}
		e, ok := toEvent(raw)
		if ok != tt.ok || e.Action != tt.action || e.Paused != (tt.state == statePaused) {
			t.Errorf("%q: got %v %q", tt.state, ok, e.Action)
		}
	}
}

func TestCompleteServiceExplainsRollback(t *testing.T) {
	c := swarmDocker(t, true)
	var raw rawEvent
	raw.Type, raw.Action, raw.Actor.ID = typeService, actionUpdate, "s1"
	raw.Actor.Attributes = map[string]string{attrName: "shop_api", attrUpdateState: "rollback_started"}
	e, _ := toEvent(raw)
	e, found, err := c.CompleteService(context.Background(), e)
	if err != nil || !found {
		t.Fatal(found, err)
	}
	if e.Container.Project != "shop" || e.Previous != "api:1" || e.Detail != "rolled back, exited with code 3" {
		t.Errorf("got %+v", e)
	}
}
