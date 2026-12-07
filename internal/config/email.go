package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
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
	if !domain.ValidAddress(e.From) {
		return fmt.Errorf("email.from: %q is not a plain address like bellow@example.com", e.From)
	}
	return validateAllowed("email.allowed_domains", e.AllowedDomains, domain.ValidDomain)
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
