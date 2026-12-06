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
)

// maxSlackResponse bounds what bellow reads back from Slack.
const maxSlackResponse = 64 << 10

// slackHints explain the Slack errors people run into while setting up.
var slackHints = map[string]string{
	"not_in_channel":    "invite the bot to the channel",
	"channel_not_found": "check the channel name, and invite the bot if it is private",
	"invalid_auth":      "check the bot token",
	"missing_scope":     "give the bot the chat:write scope",
}

// messageGone are the errors chat.update gives when there is nothing left
// to update.
var messageGone = map[string]bool{"message_not_found": true, "cant_update_message": true, "channel_not_found": true}

// slackError is an ok:false answer from Slack.
type slackError struct {
	method string
	code   string
}

func (e *slackError) Error() string {
	if hint, ok := slackHints[e.code]; ok {
		return fmt.Sprintf("slack %s: %s (%s)", e.method, e.code, hint)
	}
	return fmt.Sprintf("slack %s: %s", e.method, e.code)
}

// isMessageGone reports whether err means the message to update is gone.
func isMessageGone(err error) bool {
	var se *slackError
	return errors.As(err, &se) && messageGone[se.code]
}

type slackResponse struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Channel string `json:"channel"`
	TS      string `json:"ts"`
}

// call sends one Web API request and turns ok:false into an error.
func (s *Slack) call(ctx context.Context, method string, payload map[string]any) (slackResponse, error) {
	var out slackResponse
	body, err := json.Marshal(payload)
	if err != nil {
		return out, fmt.Errorf("encode slack message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+method, bytes.NewReader(body))
	if err != nil {
		return out, fmt.Errorf("build slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("slack %s: %w", method, withoutURL(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("slack %s: %s", method, resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxSlackResponse)).Decode(&out); err != nil {
		return out, fmt.Errorf("slack %s: read answer: %w", method, err)
	}
	if !out.OK {
		return out, &slackError{method: method, code: out.Error}
	}
	return out, nil
}

// withoutURL drops the request URL from an HTTP error. Not secret for the
// Web API, but it keeps logs short.
func withoutURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
