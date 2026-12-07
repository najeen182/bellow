package docker

import (
	"regexp"
	"strings"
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
)

// updateActions maps Swarm's update states to tracker actions. A rollback
// is a failure as soon as it starts; how it ends adds nothing.
var updateActions = map[string]tracker.Action{
	"updating":        tracker.ActionUpdateStarted,
	"completed":       tracker.ActionUpdateCompleted,
	"paused":          tracker.ActionUpdateFailed,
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
		Time:      time.Unix(0, raw.TimeNano),
	}, true
}

// rawService is the part of a Swarm service bellow reads.
type rawService struct {
	ID           string      `json:"ID"`
	Spec         serviceSpec `json:"Spec"`
	PreviousSpec *serviceSpec
	UpdateStatus *struct {
		State   string `json:"State"`
		Message string `json:"Message"`
	} `json:"UpdateStatus"`
}

type serviceSpec struct {
	Name         string            `json:"Name"`
	Labels       map[string]string `json:"Labels"`
	TaskTemplate struct {
		ContainerSpec struct {
			Image  string            `json:"Image"`
			Labels map[string]string `json:"Labels"`
		} `json:"ContainerSpec"`
	} `json:"TaskTemplate"`
}

// container describes the service the way bellow describes a compose
// service: its stack is the project. bellow.* labels may sit on the
// service (deploy.labels) or its containers (labels).
func (s rawService) container() domain.Container {
	stack := s.Spec.Labels[labelStack]
	service := strings.TrimPrefix(s.Spec.Name, stack+"_")
	if stack == "" {
		stack = s.Spec.Name
	}
	labels := bellowLabels(s.Spec.TaskTemplate.ContainerSpec.Labels)
	for k, v := range bellowLabels(s.Spec.Labels) {
		if labels == nil {
			labels = map[string]string{}
		}
		labels[k] = v
	}
	return domain.Container{
		ID: s.ID, Name: s.Spec.Name, Project: stack, Service: service,
		Image: stripDigest(s.Spec.TaskTemplate.ContainerSpec.Image), Labels: labels, Swarm: true,
	}
}

// stripDigest drops the digest Swarm pins next to the tag.
func stripDigest(image string) string {
	ref, _, _ := strings.Cut(image, "@")
	return ref
}
