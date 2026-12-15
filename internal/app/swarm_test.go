package app

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

func TestCheckPausedReportsRecovery(t *testing.T) {
	var got []domain.Rollout
	opts := tracker.Options{Timing: domain.Timing{Settle: 10 * time.Second, Deadline: time.Minute}, AnnounceAfter: time.Minute}
	tr := tracker.New(opts, func(r domain.Rollout) { got = append(got, r) })
	api := domain.Container{ID: "s1", Name: "stack_api", Project: "stack", Service: "api", Image: "api:2", Swarm: true}
	tr.Handle(tracker.Event{Action: tracker.ActionUpdateStarted, Container: api, Previous: "api:1", Time: t0})
	tr.Handle(tracker.Event{Action: tracker.ActionUpdateFailed, Container: api, Paused: true, Time: t0.Add(4 * time.Second)})

	now := t0.Add(5 * time.Second)
	w := &Watcher{Docker: &fakeDocker{}, Log: slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), Now: func() time.Time { return now }}
	w.checkPaused(context.Background(), tr)
	tr.Tick(now.Add(10 * time.Second))
	if len(got) != 2 || !got[1].Recovered {
		t.Fatalf("got %+v", got)
	}
}
