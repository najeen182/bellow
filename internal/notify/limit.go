package notify

import (
	"slices"
	"sync"
	"time"
)

// Limit caps how many rollouts one target hears about per window, so a
// stack redeployed in a loop cannot flood a channel or an inbox. A rollout
// counts once however many updates it sends, so a result is never cut off
// after its progressing message got through. PerTarget 0 means no limit.
type Limit struct {
	PerTarget int
	Window    time.Duration
}

type admitted struct {
	rollout string
	at      time.Time
}

// limiter keeps the rollouts each target was sent within the window.
type limiter struct {
	Limit
	mu        sync.Mutex
	sent      map[string][]admitted
	lastSweep time.Time
}

func newLimiter(l Limit) *limiter {
	return &limiter{Limit: l, sent: map[string][]admitted{}}
}

// allow reports whether target may get an update of rollout at at, and
// counts the rollout against target if it is new.
func (l *limiter) allow(target, rollout string, at time.Time) bool {
	if l.PerTarget <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(at)
	recent := l.recent(target, at)
	if slices.ContainsFunc(recent, func(a admitted) bool { return a.rollout == rollout }) {
		return true
	}
	if len(recent) >= l.PerTarget {
		return false
	}
	l.sent[target] = append(recent, admitted{rollout: rollout, at: at})
	return true
}

// recent drops target's rollouts older than the window and returns the rest.
func (l *limiter) recent(target string, at time.Time) []admitted {
	kept := slices.DeleteFunc(l.sent[target], func(a admitted) bool { return at.Sub(a.at) >= l.Window })
	if len(kept) == 0 {
		delete(l.sent, target)
		return nil
	}
	l.sent[target] = kept
	return kept
}

// sweep forgets targets that have been quiet for a window, so the many
// targets labels can name do not pile up.
func (l *limiter) sweep(at time.Time) {
	if at.Sub(l.lastSweep) < l.Window {
		return
	}
	l.lastSweep = at
	for target := range l.sent {
		l.recent(target, at)
	}
}
