package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// Slack posts to an incoming webhook.
type Slack struct {
	// URL is the webhook. It is a secret and never logged.
	URL    string
	Client *http.Client
}

// Send posts m to the webhook.
func (s Slack) Send(ctx context.Context, m Message) error {
	body, err := json.Marshal(slackPayload(m))
	if err != nil {
		return fmt.Errorf("encode slack message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL, bytes.NewReader(body))
	if err != nil {
		return errors.New("build slack request: invalid webhook url")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("post to slack: %w", withoutURL(err))
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("post to slack: %s", resp.Status)
	}
	return nil
}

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

// slackEscape escapes the three characters Slack treats as markup.
func slackEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func truncate(s string, limit int) string {
	if runes := []rune(s); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return s
}

// withoutURL drops the request URL from an HTTP error, since a webhook
// URL is a secret.
func withoutURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
