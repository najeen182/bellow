package notify

import (
	"context"
	"fmt"
	"net/smtp"
)

// TLS modes for email.
const (
	// TLSImplicit connects with TLS straight away, usually on port 465.
	TLSImplicit = "tls"
	// TLSStartTLS upgrades a plain connection and refuses servers that
	// cannot, usually on port 587.
	TLSStartTLS = "starttls"
	// TLSNone sends in plain text. Only allowed without a login, for a
	// relay on a private network.
	TLSNone = "none"
)

// Email sends a plain-text mail per update and recipient over SMTP.
// Recipients come from labels; each gets their own mail.
type Email struct {
	Host     string
	Port     int
	TLS      string
	Username string
	// Password is a secret and never logged.
	Password string
	From     string
}

// Send delivers m to the address to.
func (e Email) Send(ctx context.Context, m Message, to string) error {
	client, err := e.connect(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	if e.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", e.Username, e.Password, e.Host)); err != nil {
			return fmt.Errorf("smtp login: %w", err)
		}
	}
	if err := client.Mail(e.From); err != nil {
		return fmt.Errorf("smtp sender: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp recipient %s: %w", to, err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := w.Write(e.message(m, to)); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp send: %w", err)
	}
	return client.Quit()
}
