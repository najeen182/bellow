package docker

import (
	"context"
	"fmt"
	"net/url"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	tasksPath        = "/tasks"
	taskStateRunning = "running"
)

// rawTask is the part of a Swarm task bellow reads.
type rawTask struct {
	Spec   taskSpec `json:"Spec"`
	Status struct {
		State string `json:"State"`
	} `json:"Status"`
}

// TasksRunning reports whether every task Swarm wants running for service
// runs, and runs the service's current spec. That is how a service whose
// update paused shows it came up after all.
func (c *Client) TasksRunning(ctx context.Context, service domain.Container) (bool, error) {
	var s rawService
	if err := c.getJSON(ctx, fmt.Sprintf(servicePath, url.PathEscape(service.ID)), nil, &s); err != nil {
		return false, fmt.Errorf("inspect service %s: %w", service.Name, err)
	}
	var tasks []rawTask
	query := filters(map[string][]string{"service": {s.ID}, "desired-state": {taskStateRunning}})
	if err := c.getJSON(ctx, tasksPath, query, &tasks); err != nil {
		return false, fmt.Errorf("list tasks of %s: %w", service.Name, err)
	}
	return allRunning(tasks, s.Spec.TaskTemplate), nil
}

// allRunning reports whether there are tasks and each runs want.
func allRunning(tasks []rawTask, want taskSpec) bool {
	for _, t := range tasks {
		same := t.Spec.ContainerSpec.Image == want.ContainerSpec.Image && t.Spec.ForceUpdate == want.ForceUpdate
		if t.Status.State != taskStateRunning || !same {
			return false
		}
	}
	return len(tasks) > 0
}
