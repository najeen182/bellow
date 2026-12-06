package config

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/najeen182/bellow/internal/notify"
)

const maxPort = 65535

func (e *Email) validate() error {
	if e.Host == "" || strings.ContainsAny(e.Host, " /\r\n") {
		return errors.New("email.host: set the SMTP server name")
	}
	if e.Port < 1 || e.Port > maxPort {
		return fmt.Errorf("email.port: %d is not a port", e.Port)
	}
	switch e.TLS {
	case notify.TLSImplicit, notify.TLSStartTLS:
	case notify.TLSNone:
		if e.Username != "" {
			return errors.New("email.tls: none would send the password in plain text; use starttls or tls")
		}
	default:
		return fmt.Errorf("email.tls: %q, use %s, %s or %s", e.TLS, notify.TLSStartTLS, notify.TLSImplicit, notify.TLSNone)
	}
	if err := oneSecret("email.password", e.PasswordEnv, e.PasswordFile, e.Username != ""); err != nil {
		return err
	}
	if err := checkAddress("email.from", e.From); err != nil {
		return err
	}
	if len(e.To) == 0 {
		return errors.New("email.to: add at least one address")
	}
	for _, to := range e.To {
		if err := checkAddress("email.to", to); err != nil {
			return err
		}
	}
	return nil
}

// checkAddress accepts a bare address like ops@example.com. Display names
// are left out so nothing user-written ends up in a mail header.
func checkAddress(field, addr string) error {
	parsed, err := mail.ParseAddress(addr)
	if err != nil || parsed.Address != addr || parsed.Name != "" {
		return fmt.Errorf("%s: %q is not a plain address like ops@example.com", field, addr)
	}
	return nil
}

// oneSecret checks that a secret comes from exactly one of an env var or a
// file, or from neither when it is optional.
func oneSecret(field, env, file string, required bool) error {
	switch {
	case env != "" && file != "":
		return fmt.Errorf("%s: set %s_env or %s_file, not both", field, field, field)
	case required && env == "" && file == "":
		return fmt.Errorf("%s: set %s_env or %s_file", field, field, field)
	}
	return nil
}
