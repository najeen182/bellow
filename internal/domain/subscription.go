package domain

import (
	"fmt"
	"slices"
	"strconv"
)

// maxTargets caps the recipients one label can name, since labels are
// written by whoever deploys a stack.
const maxTargets = 20

// Subscription is one channel a project wants updates on.
type Subscription struct {
	Channel string
	// Targets are Slack channels or email addresses.
	Targets []string
	// On lists the statuses to send. Empty means all.
	On []Status
}

// Wants reports whether s asks for status.
func (s Subscription) Wants(status Status) bool {
	return len(s.On) == 0 || slices.Contains(s.On, status)
}

// Subscriptions reads what a project's services ask for, one label set per
// service. bellow.enabled on any service turns the project on; without it
// there is nothing. Each service's .on applies to its own targets only. Bad
// values are returned as errors next to the subscriptions that are fine.
func Subscriptions(sets ...map[string]string) ([]Subscription, []error) {
	if !slices.ContainsFunc(sets, enabled) {
		return nil, nil
	}
	var subs []Subscription
	var errs []error
	for _, labels := range sets {
		s, e := fromLabels(labels)
		subs, errs = append(subs, s...), append(errs, e...)
	}
	return subs, errs
}

func enabled(labels map[string]string) bool {
	on, _ := strconv.ParseBool(labels[LabelEnabled])
	return on
}

// fromLabels reads the subscriptions in one service's labels.
func fromLabels(labels map[string]string) ([]Subscription, []error) {
	var subs []Subscription
	var errs []error
	for _, channel := range Channels {
		targets := SplitList(labels[LabelPrefix+channel])
		if len(targets) == 0 {
			continue
		}
		sub, err := subscription(channel, targets, labels[LabelPrefix+channel+onSuffix])
		if err != nil {
			errs = append(errs, err)
			continue
		}
		subs = append(subs, sub)
	}
	return subs, errs
}

func subscription(channel string, targets []string, on string) (Subscription, error) {
	label := LabelPrefix + channel
	if len(targets) > maxTargets {
		return Subscription{}, fmt.Errorf("%s: more than %d targets", label, maxTargets)
	}
	for _, target := range targets {
		if !ValidTarget(channel, target) {
			return Subscription{}, fmt.Errorf("%s: %q is not a valid %s target", label, target, channel)
		}
	}
	sub := Subscription{Channel: channel, Targets: targets}
	for _, s := range SplitList(on) {
		if !slices.Contains(Statuses, Status(s)) {
			return Subscription{}, fmt.Errorf("%s%s: unknown status %q, use %v", label, onSuffix, s, Statuses)
		}
		sub.On = append(sub.On, Status(s))
	}
	return sub, nil
}
