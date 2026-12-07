package notify

import (
	"bytes"
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestDispatchSkipsTargetsNotAllowed(t *testing.T) {
	var logs bytes.Buffer
	d := newDispatcher(&fakeNotifier{}, &fakeNotifier{}, &logs)
	d.allow = domain.Allowlists{domain.ChannelSlack: {"deploys"}, domain.ChannelEmail: {"example.com"}}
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
