package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
	"github.com/najeen182/bellow/internal/tracker"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

// fakeDocker serves one batch of events and then holds the stream open
// until the test ends.
type fakeDocker struct {
	mu     sync.Mutex
	events []tracker.Event
	calls  int
}

func (f *fakeDocker) Containers(context.Context) ([]domain.Container, error) {
	return []domain.Container{{ID: "old", Project: "shop", Service: "web", Image: "web:1", ImageID: "a"}}, nil
}

func (f *fakeDocker) Inspect(_ context.Context, c domain.Container) (domain.Container, bool, error) {
	c.HasHealthcheck = true
	return c, c.ID != "gone", nil
}

func (f *fakeDocker) Services(context.Context) ([]domain.Container, error) { return nil, nil }

func (f *fakeDocker) CompleteService(_ context.Context, e tracker.Event) (tracker.Event, bool, error) {
	e.Container.Project, e.Container.Service, e.Container.Image = "stack", "api", "api:2"
	e.Previous = "api:1"
	return e, true, nil
}

func (f *fakeDocker) TasksRunning(context.Context, domain.Container) (bool, error) { return true, nil }

func (f *fakeDocker) Events(ctx context.Context, since time.Time, fn func(tracker.Event)) (time.Time, error) {
	f.mu.Lock()
	f.calls++
	batch := f.events
	f.events = nil
	f.mu.Unlock()
	for _, e := range batch {
		fn(e)
	}
	<-ctx.Done()
	return since, errors.New("stream closed")
}

func TestWatcherPublishesRollout(t *testing.T) {
	newWeb := domain.Container{ID: "new", Project: "shop", Service: "web", Image: "web:2", ImageID: "b"}
	docker := &fakeDocker{events: []tracker.Event{
		{Action: tracker.ActionCreate, Container: domain.Container{ID: "gone", Project: "shop", Service: "web", ImageID: "c"}, Time: t0},
		{Action: tracker.ActionCreate, Container: newWeb, Time: t0},
		{Action: tracker.ActionHealthy, Container: newWeb, Time: t0.Add(5 * time.Second)},
	}}
	got := make(chan notify.Message, 4)
	w := &Watcher{
		Docker:  docker,
		Options: tracker.Options{Timing: domain.Timing{Settle: time.Second, Deadline: time.Minute}, AnnounceAfter: time.Minute},
		Server:  "prod-1",
		Publish: func(m notify.Message) { got <- m },
		Log:     slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		Now:     func() time.Time { return t0 },
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = w.Run(ctx) }()

	select {
	case m := <-got:
		c := m.Rollout.Changes[0]
		if m.Rollout.Status != domain.StatusHealthy || c.From != "web:1" || c.To != "web:2" || m.Server != "prod-1" {
			t.Errorf("got %+v", m)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no rollout published")
	}
}
