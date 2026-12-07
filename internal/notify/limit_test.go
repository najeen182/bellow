package notify

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(Limit{PerTarget: 2, Window: time.Hour})
	steps := []struct {
		target, rollout string
		after           time.Duration
		want            bool
	}{
		{"ops", "r1", 0, true},
		{"ops", "r1", time.Minute, true}, // the result of an admitted rollout
		{"ops", "r2", 2 * time.Minute, true},
		{"ops", "r3", 3 * time.Minute, false},
		{"ops", "r3", 4 * time.Minute, false}, // still over the limit
		{"oncall", "r3", 4 * time.Minute, true},
		{"ops", "r3", 61 * time.Minute, true}, // r1 has left the window
		{"ops", "r4", 62 * time.Minute, true}, // and r2 now too
		{"ops", "r5", 63 * time.Minute, false},
	}
	for i, s := range steps {
		if got := l.allow(s.target, s.rollout, t0.Add(s.after)); got != s.want {
			t.Errorf("step %d: allow(%s, %s) = %v, want %v", i, s.target, s.rollout, got, s.want)
		}
	}
}

func TestLimiterForgetsQuietTargets(t *testing.T) {
	l := newLimiter(Limit{PerTarget: 1, Window: time.Hour})
	l.allow("a", "r1", t0)
	l.allow("b", "r1", t0.Add(2*time.Hour))
	if _, ok := l.sent["a"]; ok || len(l.sent) != 1 {
		t.Errorf("quiet target kept: %v", l.sent)
	}
}

func TestNoLimit(t *testing.T) {
	l := newLimiter(Limit{})
	for i := range 100 {
		if !l.allow("ops", string(rune('a'+i)), t0) {
			t.Fatal("zero limit should allow everything")
		}
	}
}
