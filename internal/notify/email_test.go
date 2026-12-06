package notify

import (
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestEmailMessage(t *testing.T) {
	e := Email{From: "bellow@example.com", To: []string{"a@example.com", "b@example.com"}}
	m := sample(domain.StatusDegraded)
	m.Rollout.Finished = m.At
	msg := string(e.message(m))

	head, body, ok := strings.Cut(msg, "\r\n\r\n")
	if !ok {
		t.Fatal("no blank line between headers and body")
	}
	for _, want := range []string{
		"From: bellow@example.com", "To: a@example.com, b@example.com",
		"Subject: [bellow] shop degraded on prod-1", "Content-Type: text/plain; charset=utf-8",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("headers miss %q:\n%s", want, head)
		}
	}
	if !strings.Contains(body, "shop is degraded on prod-1") || !strings.Contains(body, "Finished:") {
		t.Errorf("unexpected body:\n%s", body)
	}
}

func TestSubjectCannotInjectHeaders(t *testing.T) {
	m := sample(domain.StatusHealthy)
	m.Rollout.Project = "shop\r\nBcc: evil@example.com"
	msg := string(Email{From: "a@example.com", To: []string{"b@example.com"}}.message(m))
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
