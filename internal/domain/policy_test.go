package domain

import "testing"

func TestPolicy(t *testing.T) {
	p := Policy{
		Global: Allowlists{ChannelEmail: {"example.com"}},
		Projects: map[string]Allowlists{
			"shop": {ChannelSlack: {"#shop-deploys"}, ChannelEmail: {"Team@example.com"}},
			"wiki": {ChannelEmail: {"docs@example.com"}},
		},
	}
	tests := []struct {
		project, channel, target string
		want                     bool
	}{
		{"shop", ChannelSlack, "shop-deploys", true},
		{"shop", ChannelEmail, "team@example.com", true},
		{"shop", ChannelEmail, "intruder@example.com", false}, // allowed domain, not pinned
		{"shop", ChannelSlack, "general", false},
		{"wiki", ChannelSlack, "wiki", false}, // listed without slack: none
		{"blog", ChannelSlack, "anything", true},
		{"blog", ChannelEmail, "a@example.com", true},
		{"blog", ChannelEmail, "a@gmail.com", false}, // global still applies
	}
	for _, tt := range tests {
		if got := p.Allows(tt.project, tt.channel, tt.target); got != tt.want {
			t.Errorf("Allows(%s, %s, %s) = %v, want %v", tt.project, tt.channel, tt.target, got, tt.want)
		}
	}
	if !(Policy{}).Allows("any", ChannelEmail, "a@b.example") {
		t.Error("empty policy should allow any target")
	}
}
