package domain

import (
	"slices"
	"strings"
)

// Labels a compose service uses to ask for notifications.
const (
	LabelPrefix  = "bellow."
	LabelEnabled = LabelPrefix + "enabled"
	// onSuffix limits a channel to some statuses: bellow.slack.on.
	onSuffix = ".on"
	listSep  = ","
)

// Channels bellow can notify, used as label names: bellow.slack,
// bellow.email, bellow.webhook.
const (
	ChannelSlack   = "slack"
	ChannelEmail   = "email"
	ChannelWebhook = "webhook"
)

// Channels lists every channel.
var Channels = []string{ChannelSlack, ChannelEmail, ChannelWebhook}

// SplitList reads a comma-separated label value, trimmed and without
// duplicates or blanks.
func SplitList(value string) []string {
	var out []string
	for _, item := range strings.Split(value, listSep) {
		item = strings.TrimSpace(item)
		if item != "" && !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	return out
}
