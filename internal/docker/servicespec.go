package docker

import (
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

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
	TaskTemplate taskSpec          `json:"TaskTemplate"`
}

// taskSpec is what a task runs. ForceUpdate tells a forced redeploy's
// tasks from the ones it replaces, which run the same image.
type taskSpec struct {
	ContainerSpec struct {
		Image  string            `json:"Image"`
		Labels map[string]string `json:"Labels"`
	} `json:"ContainerSpec"`
	ForceUpdate uint64 `json:"ForceUpdate"`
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
