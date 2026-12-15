package docker

import (
	"regexp"
	"time"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

const (
	typeService     = "service"
	actionUpdate    = "update"
	attrUpdateState = "updatestate.new"
	labelStack      = "com.docker.stack.namespace"
	stateRollback   = "rollback_started"
	statePaused     = "paused"
)

// updateActions maps Swarm's update states to tracker actions. A rollback
// is a failure as soon as it starts; how it ends adds nothing.
var updateActions = map[string]tracker.Action{
	"updating":        tracker.ActionUpdateStarted,
	"completed":       tracker.ActionUpdateCompleted,
	statePaused:       tracker.ActionUpdateFailed,
	stateRollback:     tracker.ActionUpdateFailed,
	"rollback_paused": tracker.ActionUpdateFailed,
}

// taskInMessage finds the task Swarm blames, as in "update paused due to
// failure or early termination of task 2keck3ilbix3".
var taskInMessage = regexp.MustCompile(`\btask ([a-z0-9]{10,64})\b`)

// serviceEvent turns a service update into a tracker event. Only changes of
// the update state count: a stack deploy that changes nothing still sends
// plain update events.
func serviceEvent(raw rawEvent) (tracker.Event, bool) {
	state := raw.Actor.Attributes[attrUpdateState]
	action, ok := updateActions[state]
	if raw.Action != actionUpdate || !ok {
		return tracker.Event{}, false
	}
	return tracker.Event{
		Action:    action,
		Container: domain.Container{ID: raw.Actor.ID, Name: raw.Actor.Attributes[attrName], Swarm: true},
		Detail:    state,
		Paused:    state == statePaused,
		Time:      time.Unix(0, raw.TimeNano),
	}, true
}
