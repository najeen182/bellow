package domain

import (
	"strings"
	"testing"
)

func TestValidTarget(t *testing.T) {
	tests := []struct {
		channel, target string
		want            bool
	}{
		{ChannelSlack, "#ops", true},
		{ChannelSlack, "Ops Team", false},
		{ChannelEmail, "ops@example.com", true},
		{ChannelEmail, "Ops <ops@example.com>", false},
		{ChannelWebhook, "ops", true},
		{ChannelWebhook, "pager_duty-2", true},
		{ChannelWebhook, "Ops", false},
		{ChannelWebhook, "-ops", false},
		{ChannelWebhook, "https://example.com/hook", false},
		{ChannelWebhook, strings.Repeat("a", 64), false},
		{"teams", "ops", false},
	}
	for _, tt := range tests {
		if got := ValidTarget(tt.channel, tt.target); got != tt.want {
			t.Errorf("ValidTarget(%q, %q) = %v, want %v", tt.channel, tt.target, got, tt.want)
		}
	}
}
