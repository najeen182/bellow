package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WebhookEndpoint is where one named webhook posts. Both fields are secrets
// and never logged.
type WebhookEndpoint struct {
	URL string
	// Secret signs each request when set.
	Secret string
}

// Webhook posts each update as JSON to the endpoint a label names. Labels
// only name endpoints from the config, so they can't choose the URL.
type Webhook struct {
	endpoints map[string]WebhookEndpoint
	client    *http.Client
	now       func() time.Time
}

// NewWebhook returns a webhook notifier for endpoints, keyed by name. It
// refuses redirects, which could downgrade to plain http or carry a signed
// request somewhere else.
func NewWebhook(endpoints map[string]WebhookEndpoint, client *http.Client, now func() time.Time) *Webhook {
	noRedirects := *client
	noRedirects.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Webhook{endpoints: endpoints, client: &noRedirects, now: now}
}

// Send posts m to the webhook named name.
func (w *Webhook) Send(ctx context.Context, m Message, name string) error {
	endpoint, ok := w.endpoints[name]
	if !ok {
		return fmt.Errorf("webhook %s is not configured", name)
	}
	body, err := json.Marshal(newWebhookPayload(m))
	if err != nil {
		return fmt.Errorf("encode webhook %s: %w", name, err)
	}
	req, err := newWebhookRequest(ctx, endpoint, body, w.now())
	if err != nil {
		return fmt.Errorf("build webhook %s request: %w", name, withoutURL(err))
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook %s: %w", name, withoutURL(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if err := drain(resp); err != nil {
		return fmt.Errorf("webhook %s: read answer: %w", name, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("webhook %s: %s", name, resp.Status)
	}
	return nil
}
