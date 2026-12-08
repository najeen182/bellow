package domain

import (
	"fmt"
	"strings"
	"testing"
)

func TestSubscriptions(t *testing.T) {
	subs, errs := Subscriptions(map[string]string{
		LabelEnabled:      "true",
		"bellow.slack":    "millmarket-deployment, #ops,millmarket-deployment",
		"bellow.slack.on": "progressing,degraded",
		"bellow.email":    "ops@example.com",
	})
	if len(errs) != 0 || len(subs) != 2 {
		t.Fatalf("subs %+v errs %v", subs, errs)
	}
	slack, email := subs[0], subs[1]
	if strings.Join(slack.Targets, " ") != "millmarket-deployment #ops" || slack.Wants(StatusHealthy) || !slack.Wants(StatusDegraded) {
		t.Errorf("slack %+v", slack)
	}
	if email.Targets[0] != "ops@example.com" || !email.Wants(StatusHealthy) {
		t.Errorf("email %+v", email)
	}
}

func TestSubscriptionsNeedEnabled(t *testing.T) {
	for _, enabled := range []string{"", "false", "nope"} {
		subs, _ := Subscriptions(map[string]string{LabelEnabled: enabled, "bellow.slack": "ops"})
		if len(subs) != 0 {
			t.Errorf("enabled=%q still subscribed", enabled)
		}
	}
}

func TestSubscriptionsRejectBadLabels(t *testing.T) {
	tests := map[string]string{
		"bellow.slack":    "<!channel>",
		"bellow.email":    "Boss <boss@example.com>",
		"bellow.slack.on": "sync-failed",
		"bellow.webhook":  "https://attacker.example.com/hook",
	}
	for key, value := range tests {
		labels := map[string]string{LabelEnabled: "true", "bellow.slack": "ops", key: value}
		if _, errs := Subscriptions(labels); len(errs) == 0 {
			t.Errorf("%s=%q accepted", key, value)
		}
	}
	addrs := make([]string, maxTargets+1)
	for i := range addrs {
		addrs[i] = fmt.Sprintf("user%d@example.com", i)
	}
	labels := map[string]string{LabelEnabled: "true", "bellow.email": strings.Join(addrs, ",")}
	if _, errs := Subscriptions(labels); len(errs) == 0 {
		t.Error("too many targets accepted")
	}
}

func TestOnIsPerService(t *testing.T) {
	web := map[string]string{LabelEnabled: "true", "bellow.email": "team@example.com"}
	api := map[string]string{"bellow.email": "oncall@example.com", "bellow.email.on": "degraded"}
	subs, errs := Subscriptions(web, api)
	if len(errs) != 0 || len(subs) != 2 {
		t.Fatalf("subs %+v errs %v", subs, errs)
	}
	if !subs[0].Wants(StatusHealthy) || subs[1].Wants(StatusHealthy) {
		t.Errorf("api's .on leaked onto web: %+v", subs)
	}
	if subs, _ := Subscriptions(api); len(subs) != 0 {
		t.Error("project without bellow.enabled subscribed")
	}
}
