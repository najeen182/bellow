package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

// fakeSlack records Web API calls and answers like Slack does.
type fakeSlack struct {
	mu     sync.Mutex
	calls  []string
	bodies []map[string]any
	answer string // error code to return, empty for ok
}

func (f *fakeSlack) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fmt.Sprintf("%s %s %s", r.URL.Path, r.Header.Get("Authorization"), body["channel"]))
	f.bodies = append(f.bodies, body)
	if f.answer != "" {
		_, _ = fmt.Fprintf(w, `{"ok":false,"error":%q}`, f.answer)
		f.answer = ""
		return
	}
	_, _ = fmt.Fprint(w, `{"ok":true,"channel":"C0123456789","ts":"1700000000.000100"}`)
}

func newFakeSlack(t *testing.T) (*fakeSlack, *Slack) {
	t.Helper()
	fake := &fakeSlack{}
	srv := httptest.NewTLSServer(fake)
	t.Cleanup(srv.Close)
	return fake, NewSlack("xoxb-test", srv.Client(), srv.URL)
}

func TestSlackUpdatesProgressingMessage(t *testing.T) {
	fake, s := newFakeSlack(t)
	ctx := context.Background()
	if err := s.Send(ctx, sample(domain.StatusProgressing), "deploys"); err != nil {
		t.Fatal(err)
	}
	if err := s.Send(ctx, sample(domain.StatusDegraded), "deploys"); err != nil {
		t.Fatal(err)
	}
	want := "/chat.postMessage Bearer xoxb-test deploys|/chat.update Bearer xoxb-test C0123456789"
	if got := strings.Join(fake.calls, "|"); got != want {
		t.Errorf("calls\n got %s\nwant %s", got, want)
	}
	if fake.bodies[1]["ts"] != "1700000000.000100" || fake.bodies[1]["text"] != "Degraded: shop · prod-1 · after 42s · api exited with code 1" {
		t.Errorf("update body %v", fake.bodies[1])
	}
	if len(s.posts) != 0 {
		t.Error("finished rollout still remembered")
	}
}

func TestSlackPostsAgainWhenMessageIsGone(t *testing.T) {
	fake, s := newFakeSlack(t)
	ctx := context.Background()
	_ = s.Send(ctx, sample(domain.StatusProgressing), "deploys")
	fake.answer = "message_not_found"
	if err := s.Send(ctx, sample(domain.StatusHealthy), "deploys"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 3 || !strings.HasPrefix(fake.calls[2], "/chat.postMessage") {
		t.Errorf("calls %v", fake.calls)
	}
}

func TestSlackErrorsExplain(t *testing.T) {
	fake, s := newFakeSlack(t)
	fake.answer = "not_in_channel"
	err := s.Send(context.Background(), sample(domain.StatusHealthy), "private")
	if err == nil || !strings.Contains(err.Error(), "invite the bot") {
		t.Errorf("got %v", err)
	}
}
