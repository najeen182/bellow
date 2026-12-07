package notify

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

type fakeNotifier struct {
	mu    sync.Mutex
	sent  []string
	fails int
}

func (f *fakeNotifier) Send(_ context.Context, m Message, target string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fails > 0 {
		f.fails--
		return errors.New("try again")
	}
	f.sent = append(f.sent, target+":"+string(m.Rollout.Status))
	return nil
}

func (f *fakeNotifier) got() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.sent, " ")
}

func newDispatcher(slack, email Notifier, logs *bytes.Buffer) *Dispatcher {
	notifiers := map[string]Notifier{domain.ChannelSlack: slack}
	if email != nil {
		notifiers[domain.ChannelEmail] = email
	}
	d := NewDispatcher(notifiers, nil, slog.New(slog.NewTextHandler(logs, nil)), false)
	d.backoff = time.Millisecond
	return d
}

func labelled(status domain.Status, sets ...map[string]string) Message {
	m := sample(status)
	m.Rollout.LabelSets = sets
	return m
}

func TestDispatchFollowsLabels(t *testing.T) {
	slack, email := &fakeNotifier{fails: 1}, &fakeNotifier{}
	var logs bytes.Buffer
	d := newDispatcher(slack, email, &logs)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx)

	web := map[string]string{domain.LabelEnabled: "true", "bellow.slack": "deploys,ops", "bellow.email": "team@example.com"}
	api := map[string]string{"bellow.slack": "ops", "bellow.email": "oncall@example.com", "bellow.email.on": "degraded"}
	d.Publish(labelled(domain.StatusHealthy, web, api))
	d.Publish(labelled(domain.StatusHealthy, map[string]string{"bellow.slack": "not-enabled"}))
	d.Publish(labelled(domain.StatusDegraded, web, api))

	want := "deploys:healthy ops:healthy deploys:degraded ops:degraded"
	wantMail := "team@example.com:healthy team@example.com:degraded oncall@example.com:degraded"
	deadline := time.Now().Add(2 * time.Second)
	for (slack.got() != want || email.got() != wantMail) && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if slack.got() != want || email.got() != wantMail {
		t.Errorf("slack %q, email %q", slack.got(), email.got())
	}
}

func TestDispatchWarnsAboutMissingChannel(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, nil, &logs)
	d.Publish(labelled(domain.StatusHealthy, map[string]string{domain.LabelEnabled: "true", "bellow.email": "a@example.com"}))
	if !strings.Contains(logs.String(), "email but it is not configured") {
		t.Errorf("no warning: %s", logs.String())
	}
}
