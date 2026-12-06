package notify

import (
	"bytes"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

func TestPublishNeverBlocks(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, nil, &logs)
	m := labelled(domain.StatusHealthy, map[string]string{domain.LabelEnabled: "true", "bellow.slack": "ops"})
	done := make(chan struct{})
	go func() {
		for range queueSize + 10 {
			d.Publish(m)
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a full queue")
	}
}
