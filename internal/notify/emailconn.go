package notify

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
)

// connect dials the server and makes sure the connection is encrypted
// before anything else is said, unless TLS is explicitly off.
func (e Email) connect(ctx context.Context) (*smtp.Client, error) {
	addr := net.JoinHostPort(e.Host, strconv.Itoa(e.Port))
	tlsConfig := &tls.Config{ServerName: e.Host, MinVersion: tls.VersionTLS12}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("smtp connect: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	if e.TLS == TLSImplicit {
		conn = tls.Client(conn, tlsConfig)
	}
	client, err := smtp.NewClient(conn, e.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("smtp hello: %w", err)
	}
	if e.TLS != TLSStartTLS {
		return client, nil
	}
	if ok, _ := client.Extension("STARTTLS"); !ok {
		_ = client.Close()
		return nil, errors.New("smtp server does not offer STARTTLS; refusing to send in plain text")
	}
	if err := client.StartTLS(tlsConfig); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("smtp starttls: %w", err)
	}
	return client, nil
}
