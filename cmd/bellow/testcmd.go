package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/najeen182/bellow/internal/config"
	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/notify"
)

// sendTest sends a sample rollout to the given targets, which are checked
// the same way labels are, allow lists included, so the setup can be tried
// without a deploy.
func sendTest(ctx context.Context, cfg config.Config, notifiers map[string]notify.Notifier, targets map[string]string) error {
	now := time.Now()
	msg := notify.Message{Server: cfg.Server, At: now, Rollout: domain.Rollout{
		Project: "bellow-test", Status: domain.StatusHealthy,
		Started: now.Add(-42 * time.Second), Finished: now,
		Changes: []domain.Change{{Service: "web", From: "nginx:1.27.4", To: "nginx:1.27.5", Phase: domain.PhaseReady}},
	}}
	labels := map[string]string{domain.LabelEnabled: "true"}
	for channel, value := range targets {
		if value != "" {
			labels[domain.LabelPrefix+channel] = value
		}
	}
	allow := cfg.Allowlists()
	subs, errs := domain.Subscriptions(labels)
	if len(subs) == 0 && len(errs) == 0 {
		return errors.New("nothing to test: pass -slack channel, -email address or -webhook name")
	}
	for _, sub := range subs {
		n, ok := notifiers[sub.Channel]
		if !ok {
			errs = append(errs, fmt.Errorf("%s is not set up in the config", sub.Channel))
			continue
		}
		for _, target := range sub.Targets {
			if !allow.Allows(sub.Channel, target) {
				errs = append(errs, fmt.Errorf("%s %s: not allowed by the config", sub.Channel, target))
				continue
			}
			if err := n.Send(ctx, msg, target); err != nil {
				errs = append(errs, fmt.Errorf("%s %s: %w", sub.Channel, target, err))
				continue
			}
			fmt.Println("sent to", sub.Channel, target)
		}
	}
	return errors.Join(errs...)
}
