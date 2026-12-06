package notify

import (
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

// Slack colours per status, the same ones Slack uses for good/warning/danger.
var slackColors = map[domain.Status]string{
	domain.StatusProgressing: "#ecb22e",
	domain.StatusHealthy:     "#2eb67d",
	domain.StatusDegraded:    "#e01e5a",
}

// slackTextLimit is Slack's limit for one section's text.
const slackTextLimit = 3000

func slackPayload(m Message) map[string]any {
	var text strings.Builder
	text.WriteString("*" + slackEscape(Headline(m)) + "*")
	for _, line := range ChangeLines(m.Rollout) {
		text.WriteString("\n• " + slackEscape(line))
	}
	section := map[string]any{"type": "mrkdwn", "text": truncate(text.String(), slackTextLimit)}
	return map[string]any{
		"text": slackEscape(Headline(m)),
		"attachments": []any{map[string]any{
			"color":  slackColors[m.Rollout.Status],
			"blocks": []any{map[string]any{"type": "section", "text": section}},
		}},
	}
}

// slackEscape escapes the three characters Slack treats as markup, so a
// project named "<!channel>" cannot ping everyone.
func slackEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func truncate(s string, limit int) string {
	if runes := []rune(s); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return s
}
