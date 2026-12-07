package domain

import (
	"slices"
	"strings"
)

const (
	channelMark = "#"
	addressAt   = "@"
)

// Allowlists holds, per channel, what the operator lets labels send to:
// Slack channels, or the domains of email addresses. Labels are written by
// whoever deploys a stack, so this is how the operator keeps them from
// naming any channel the bot is in or any address at all. A channel without
// a list allows every target.
type Allowlists map[string][]string

// Allows reports whether a label may send to target on channel.
func (a Allowlists) Allows(channel, target string) bool {
	allowed := a[channel]
	if len(allowed) == 0 {
		return true
	}
	if channel == ChannelEmail {
		target = target[strings.LastIndex(target, addressAt)+1:]
	}
	want := allowKey(target)
	return slices.ContainsFunc(allowed, func(entry string) bool { return allowKey(entry) == want })
}

// allowKey makes "#Ops" match "ops" and "Example.COM" match "example.com".
func allowKey(s string) string {
	return strings.ToLower(strings.TrimPrefix(s, channelMark))
}

// ValidDomain accepts a bare mail domain like example.com.
func ValidDomain(domain string) bool {
	return !strings.Contains(domain, addressAt) && ValidAddress("postmaster"+addressAt+domain)
}
