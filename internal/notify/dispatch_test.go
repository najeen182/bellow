package notify

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

type fakeNotifier struct {
	mu    sync.Mutex
	sent  []Message
	fails int
}

func (f *fakeNotifier) Send(_ context.Context, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fails > 0 {
		f.fails--
		return errors.New("try again")
	}
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeNotifier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

func TestDispatchRoutesAndRetries(t *testing.T) {
	all := &fakeNotifier{fails: 1}
	failures := &fakeNotifier{}
	cms := &fakeNotifier{}
	d := NewDispatcher([]Route{
		{Name: "all", Notifier: all},
		{Name: "failures", Notifier: failures, On: []domain.Status{domain.StatusDegraded}},
		{Name: "cms", Notifier: cms, Projects: []string{"cms-*"}},
	}, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), false)
	d.backoff = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx)

	d.Publish(sample(domain.StatusHealthy))
	deadline := time.Now().Add(2 * time.Second)
	for all.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if all.count() != 1 || failures.count() != 0 || cms.count() != 0 {
		t.Errorf("sent all=%d failures=%d cms=%d, want 1 0 0", all.count(), failures.count(), cms.count())
	}
}

func TestPublishNeverBlocks(t *testing.T) {
	d := NewDispatcher([]Route{{Name: "x", Notifier: &fakeNotifier{}}}, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), false)
	done := make(chan struct{})
	go func() {
		for range queueSize + 10 {
			d.Publish(sample(domain.StatusHealthy))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a full queue")
	}
}
