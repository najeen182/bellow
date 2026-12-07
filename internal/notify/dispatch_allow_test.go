package notify

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

func TestDispatchSkipsTargetsNotAllowed(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, &fakeNotifier{}, &logs)
	d.allow = domain.Policy{Global: domain.Allowlists{domain.ChannelSlack: {"deploys"}, domain.ChannelEmail: {"example.com"}}}
	d.Publish(labelled(domain.StatusHealthy, map[string]string{
		domain.LabelEnabled: "true", "bellow.slack": "deploys,general", "bellow.email": "a@example.com,b@evil.example",
	}))
	var got []string
	for len(d.queue) > 0 {
		job := <-d.queue
		got = append(got, job.target)
	}
	if strings.Join(got, " ") != "deploys a@example.com" {
		t.Errorf("queued %v", got)
	}
	if !strings.Contains(logs.String(), "target=general") || !strings.Contains(logs.String(), "target=b@evil.example") {
		t.Errorf("no warning for skipped targets: %s", logs.String())
	}
}

func TestDispatchRateLimitsTargets(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, nil, &logs)
	d.limit = newLimiter(Limit{PerTarget: 1, Window: time.Hour})
	labels := map[string]string{domain.LabelEnabled: "true", "bellow.slack": "deploys"}
	first, result, second := labelled(domain.StatusProgressing, labels), labelled(domain.StatusHealthy, labels), labelled(domain.StatusProgressing, labels)
	second.Rollout.Started = second.Rollout.Started.Add(time.Minute)
	for _, m := range []Message{first, result, second} {
		d.Publish(m)
	}
	if len(d.queue) != 2 {
		t.Errorf("queued %d, want the first rollout's progressing and result only", len(d.queue))
	}
	if !strings.Contains(logs.String(), "rate limit reached") {
		t.Errorf("no warning: %s", logs.String())
	}
}

func TestDispatchFollowsPinnedProjects(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, &fakeNotifier{}, &logs)
	d.allow = domain.Policy{Projects: map[string]domain.Allowlists{"shop": {domain.ChannelEmail: {"team@example.com"}}}}
	d.Publish(labelled(domain.StatusHealthy, map[string]string{
		domain.LabelEnabled: "true", "bellow.slack": "shop-deploys", "bellow.email": "team@example.com,intruder@example.com",
	}))
	if len(d.queue) != 1 || (<-d.queue).target != "team@example.com" {
		t.Errorf("pinned project sent beyond its targets: %s", logs.String())
	}
}
