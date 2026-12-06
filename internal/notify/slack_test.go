package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func sample(status domain.Status) Message {
	return Message{Server: "prod-1", At: t0.Add(42 * time.Second), Rollout: domain.Rollout{
		Project: "shop", Status: status, Started: t0, Reason: "api exited with code 1",
		Changes: []domain.Change{
			{Service: "web", From: "registry.example.com/team/web:1.0", To: "registry.example.com/team/web:1.1", Phase: domain.PhaseReady},
			{Service: "api", From: "api:2", To: "api:2", Phase: domain.PhaseFailed, Detail: "exited with code 1"},
		},
	}}
}

func TestSlackSend(t *testing.T) {
	var got map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	s := Slack{URL: srv.URL, Client: srv.Client()}
	if err := s.Send(context.Background(), sample(domain.StatusDegraded)); err != nil {
		t.Fatal(err)
	}
	if got["text"] != "shop is degraded on prod-1: api exited with code 1" {
		t.Errorf("text = %v", got["text"])
	}
	attachment := got["attachments"].([]any)[0].(map[string]any)
	section := attachment["blocks"].([]any)[0].(map[string]any)["text"].(map[string]any)["text"].(string)
	if attachment["color"] != slackColors[domain.StatusDegraded] ||
		!strings.Contains(section, "• web: web:1.0 → web:1.1 (ready)") ||
		!strings.Contains(section, "• api: api:2, config changed (exited with code 1)") {
		t.Errorf("unexpected section %q", section)
	}
}

func TestSlackErrorHidesURL(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	secretURL := srv.URL + "/services/SECRET"
	err := Slack{URL: secretURL, Client: srv.Client()}.Send(context.Background(), sample(domain.StatusHealthy))
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("want 403 error, got %v", err)
	}
	srv.Close()
	err = Slack{URL: secretURL, Client: srv.Client()}.Send(context.Background(), sample(domain.StatusHealthy))
	if err == nil || strings.Contains(err.Error(), "SECRET") {
		t.Errorf("error leaks the webhook URL: %v", err)
	}
}

func TestSlackEscapesMarkup(t *testing.T) {
	m := sample(domain.StatusHealthy)
	m.Rollout.Project = "<!channel> & co"
	text := slackPayload(m)["text"].(string)
	if strings.ContainsAny(text, "<>") || !strings.Contains(text, "&lt;!channel&gt; &amp; co") {
		t.Errorf("markup not escaped: %q", text)
	}
}
