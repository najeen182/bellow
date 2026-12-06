package notify

import (
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestEmailMessage(t *testing.T) {
	e := Email{From: "bellow@example.com"}
	m := sample(domain.StatusDegraded)
	m.Rollout.Finished = m.At
	msg := string(e.message(m, "a@example.com"))

	head, body, ok := strings.Cut(msg, "\r\n\r\n")
	if !ok {
		t.Fatal("no blank line between headers and body")
	}
	for _, want := range []string{
		"From: bellow@example.com", "To: a@example.com",
		"Subject: [bellow] Degraded: shop on prod-1", "Content-Type: text/plain; charset=utf-8",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("headers miss %q:\n%s", want, head)
		}
	}
	for _, want := range []string{"Degraded: shop", "prod-1 · after 42s", "api exited with code 1", "Logs:     docker logs shop-api-1"} {
		if !strings.Contains(Body(m), want) {
			t.Errorf("body misses %q:\n%s", want, Body(m))
		}
	}
	_ = body
}

func TestSubjectCannotInjectHeaders(t *testing.T) {
	m := sample(domain.StatusHealthy)
	m.Rollout.Project = "shop\r\nBcc: evil@example.com"
	msg := string(Email{From: "a@example.com"}.message(m, "b@example.com"))
	head, _, _ := strings.Cut(msg, "\r\n\r\n")
	if strings.Contains(head, "\r\nBcc:") {
		t.Errorf("header injected:\n%s", head)
	}
}

func TestClipLimitsLength(t *testing.T) {
	if got := []rune(clip(strings.Repeat("x", 500))); len(got) != maxField+1 {
		t.Errorf("clip kept %d runes", len(got))
	}
}

func TestBodyAlignsStates(t *testing.T) {
	body := Body(sample(domain.StatusHealthy))
	web := strings.Index(body, "web   1.0 → 1.1")
	if web < 0 || !strings.Contains(body, "  api   2, config changed   exit 1") {
		t.Errorf("columns not aligned:\n%s", body)
	}
}
