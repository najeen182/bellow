package notify

import (
	"fmt"
	"strings"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// Slack colours per status, the same ones Slack uses for good/warning/danger.
var slackColors = map[domain.Status]string{
	domain.StatusProgressing: "#ecb22e",
	domain.StatusHealthy:     "#2eb67d",
	domain.StatusDegraded:    "#e01e5a",
}

var slackIcons = map[domain.Status]string{
	domain.StatusProgressing: ":hourglass_flowing_sand:",
	domain.StatusHealthy:     ":white_check_mark:",
	domain.StatusDegraded:    ":x:",
}

const (
	timeoutIcon    = ":alarm_clock:"
	fallbackLayout = "15:04:05 UTC"
)

func slackPayload(m Message) map[string]any {
	v := newView(m)
	icon := slackIcons[v.status]
	if v.timedOut {
		icon = timeoutIcon
	}
	blocks := []any{
		slackSection(icon + " *" + slackEscape(v.title) + "*"),
		slackContext(slackEscape(strings.Join(v.context, separator))),
	}
	if v.reason != "" {
		blocks = append(blocks, slackSection("> "+slackEscape(v.reason)))
	}
	blocks = append(blocks, slackRows(v.rows)...)
	blocks = append(blocks, slackContext(slackFooter(v)))
	return map[string]any{
		"text": slackEscape(Headline(m)),
		"attachments": []any{map[string]any{
			"color":  slackColors[v.status],
			"blocks": blocks,
		}},
	}
}

func slackFooter(v view) string {
	if v.logs != "" {
		return "Logs: " + slackCode("docker logs "+v.logs)
	}
	footer := "Started " + slackTime(v.started)
	if !v.finished.IsZero() {
		footer += separator + "finished " + slackTime(v.finished)
	}
	return footer
}

// slackTime lets Slack show t in each reader's own time zone. The fallback,
// in UTC, is for clients that cannot.
func slackTime(t time.Time) string {
	return fmt.Sprintf("<!date^%d^{time_secs}|%s>", t.Unix(), t.UTC().Format(fallbackLayout))
}

func slackSection(text string) map[string]any {
	return map[string]any{"type": "section", "text": slackText(text)}
}

func slackContext(text string) map[string]any {
	return map[string]any{"type": "context", "elements": []any{slackText(text)}}
}

func slackText(text string) map[string]any {
	return map[string]any{"type": "mrkdwn", "text": truncate(text, slackTextLimit)}
}

// slackEscape escapes the three characters Slack treats as markup, so a
// project named "<!channel>" cannot ping everyone.
func slackEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// slackCode shows s as inline code. Backticks inside would end it early.
func slackCode(s string) string {
	return "`" + slackEscape(strings.ReplaceAll(s, "`", "")) + "`"
}

func truncate(s string, limit int) string {
	if runes := []rune(s); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return s
}
