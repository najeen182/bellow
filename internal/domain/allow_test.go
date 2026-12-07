package domain

import "testing"

func TestAllowlists(t *testing.T) {
	a := Allowlists{
		ChannelSlack: {"#deploys", "C0123456789"},
		ChannelEmail: {"Example.com"},
	}
	tests := []struct {
		channel, target string
		want            bool
	}{
		{ChannelSlack, "deploys", true},
		{ChannelSlack, "#deploys", true},
		{ChannelSlack, "C0123456789", true},
		{ChannelSlack, "general", false},
		{ChannelEmail, "ops@example.com", true},
		{ChannelEmail, "ops@EXAMPLE.com", true},
		{ChannelEmail, "ops@evil.example.com", false},
		{ChannelEmail, "ops@example.com.evil", false},
		{ChannelEmail, "ops@gmail.com", false},
	}
	for _, tt := range tests {
		if got := a.Allows(tt.channel, tt.target); got != tt.want {
			t.Errorf("Allows(%s, %s) = %v, want %v", tt.channel, tt.target, got, tt.want)
		}
	}
	if !(Allowlists{}).Allows(ChannelEmail, "anyone@anywhere.org") {
		t.Error("no list should allow any target")
	}
}

func TestValidDomain(t *testing.T) {
	for domain, want := range map[string]bool{
		"example.com":     true,
		"mail.example.io": true,
		"":                false,
		"a@example.com":   false,
		"example.com\r\n": false,
		"exa mple.com":    false,
	} {
		if got := ValidDomain(domain); got != want {
			t.Errorf("ValidDomain(%q) = %v, want %v", domain, got, want)
		}
	}
}
