package notify

import (
	"strings"
)

// maxField caps any one value taken from Docker, which bellow does not
// control, so a silly label cannot blow up a message.
const maxField = 200

// separator joins the parts of a context line.
const separator = " · "

// Headline is the one-line summary of m, without formatting. Slack shows it
// in notifications and dry runs log it.
func Headline(m Message) string {
	v := newView(m)
	parts := append([]string{v.title}, v.context...)
	if v.reason != "" {
		parts = append(parts, v.reason)
	}
	return strings.Join(parts, separator)
}

// clip shortens s to maxField runes and drops control characters, which
// have no business in a notification and could break email headers.
func clip(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if runes := []rune(s); len(runes) > maxField {
		return string(runes[:maxField]) + "…"
	}
	return s
}
