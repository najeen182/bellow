package notify

import (
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestSlackPayload(t *testing.T) {
	p := slackPayload(sample(domain.StatusDegraded))
	attachment := p["attachments"].([]any)[0].(map[string]any)
	section := attachment["blocks"].([]any)[0].(map[string]any)["text"].(map[string]any)["text"].(string)
	if attachment["color"] != slackColors[domain.StatusDegraded] ||
		!strings.Contains(section, "• web: web:1.0 → web:1.1 (ready)") ||
		!strings.Contains(section, "• api: api:2, config changed (exited with code 1)") {
		t.Errorf("unexpected section %q", section)
	}
	m := sample(domain.StatusHealthy)
	m.Rollout.Project = "<!channel> & co"
	if text := slackPayload(m)["text"].(string); strings.ContainsAny(text, "<>") {
		t.Errorf("markup not escaped: %q", text)
	}
}
