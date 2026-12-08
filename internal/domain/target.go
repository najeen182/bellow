package domain

import (
	"net/mail"
	"regexp"
	"strings"
)

// slackChannel matches a channel name (with or without #) or a channel ID.
var slackChannel = regexp.MustCompile(`^#?[a-z0-9][a-z0-9._-]{0,79}$|^[CG][A-Z0-9]{8,12}$`)

// webhookName matches the name a webhook has in the config. Labels name
// webhooks, never URLs, so whoever deploys a stack can't pick where it posts.
var webhookName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// ValidTarget checks a target taken from a label before it goes anywhere
// near an API call or a mail header.
func ValidTarget(channel, target string) bool {
	switch channel {
	case ChannelSlack:
		return slackChannel.MatchString(target)
	case ChannelEmail:
		return ValidAddress(target)
	case ChannelWebhook:
		return webhookName.MatchString(target)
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
