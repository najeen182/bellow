package domain

import (
	"net/mail"
	"regexp"
	"strings"
)

// slackChannel matches a channel name (with or without #) or a channel ID.
var slackChannel = regexp.MustCompile(`^#?[a-z0-9][a-z0-9._-]{0,79}$|^[CG][A-Z0-9]{8,12}$`)

// validTarget checks a target taken from a label before it goes anywhere
// near an API call or a mail header.
func validTarget(channel, target string) bool {
	switch channel {
	case ChannelSlack:
		return slackChannel.MatchString(target)
	case ChannelEmail:
		return ValidAddress(target)
	default:
		return false
	}
}

// ValidAddress accepts a bare address like ops@example.com: no display
// name, nothing that could end up as an extra mail header.
func ValidAddress(addr string) bool {
	parsed, err := mail.ParseAddress(addr)
	return err == nil && parsed.Address == addr && parsed.Name == "" && !strings.ContainsAny(addr, "\r\n")
}
