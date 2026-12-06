package domain

import (
	"strings"
	"testing"
	"time"
)

func TestShortImage(t *testing.T) {
	for ref, want := range map[string]string{
		"nginx:1.27.5-alpine":                              "nginx:1.27.5-alpine",
		"registry.example.com:5005/team/cms-backend:2.0.2": "cms-backend:2.0.2",
		"ghcr.io/you/app@sha256:abc":                       "app",
		"":                                                 "",
	} {
		if got := ShortImage(ref); got != want {
			t.Errorf("ShortImage(%q) = %q, want %q", ref, got, want)
		}
	}
	if !strings.HasPrefix(string(StatusDegraded), "deg") {
		t.Error("status names changed")
	}
}

func TestSplitImage(t *testing.T) {
	tests := map[string][2]string{
		"nginx:1.27.5-alpine":               {"nginx", "1.27.5-alpine"},
		"registry.example.com:5005/a/b:2.0": {"registry.example.com:5005/a/b", "2.0"},
		"registry.example.com:5005/a/b":     {"registry.example.com:5005/a/b", ""},
		"app:1@sha256:abc":                  {"app", "1"},
	}
	for ref, want := range tests {
		if repo, tag := SplitImage(ref); repo != want[0] || tag != want[1] {
			t.Errorf("SplitImage(%q) = %q, %q", ref, repo, tag)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "0s", 40 * time.Second: "40s", 42 * time.Second: "42s", 10 * time.Second: "10s", 72 * time.Second: "1m12s",
		10 * time.Minute: "10m", time.Hour: "1h", 90 * time.Minute: "1h30m",
	} {
		if got := FormatDuration(d); got != want {
			t.Errorf("FormatDuration(%s) = %q, want %q", d, got, want)
		}
	}
}
