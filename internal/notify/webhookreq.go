package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Headers bellow sets on webhook requests. The signature covers the
// timestamp too, so a receiver can turn away old requests replayed later.
const (
	HeaderTimestamp = "X-Bellow-Timestamp"
	HeaderSignature = "X-Bellow-Signature"
	signaturePrefix = "sha256="
	userAgent       = "bellow"
	// maxWebhookResponse bounds what bellow reads back from a receiver.
	maxWebhookResponse = 64 << 10
)

func newWebhookRequest(ctx context.Context, e WebhookEndpoint, body []byte, now time.Time) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.URL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	timestamp := strconv.FormatInt(now.Unix(), 10)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set(HeaderTimestamp, timestamp)
	if e.Secret != "" {
		req.Header.Set(HeaderSignature, Sign(e.Secret, timestamp, body))
	}
	return req, nil
}

// Sign returns the signature header value for body sent at timestamp:
// sha256= and the hex HMAC-SHA256 of "timestamp.body" keyed with secret.
func Sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return signaturePrefix + hex.EncodeToString(mac.Sum(nil))
}

// drain reads what is left of a response, up to a limit, so the
// connection can be reused.
func drain(resp *http.Response) error {
	_, err := io.Copy(io.Discard, io.LimitReader(resp.Body, maxWebhookResponse))
	return err
}
