package docker

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
	"github.com/najeen182/bellow/internal/tracker"
)

const (
	servicesPath = "/services"
	servicePath  = "/services/%s"
	taskPath     = "/tasks/%s"
)

// Services lists Swarm services. A host that is not a Swarm manager has
// none, which is not an error. /info is asked first, so a socket proxy that
// blocks services doesn't matter on a host without Swarm.
func (c *Client) Services(ctx context.Context) ([]domain.Container, error) {
	if c.knownNotManager(ctx) {
		return nil, nil
	}
	var list []rawService
	if err := c.getJSON(ctx, servicesPath, nil, &list); err != nil {
		var se *StatusError
		if errors.As(err, &se) && se.Code == http.StatusServiceUnavailable {
			return nil, nil
		}
		return nil, fmt.Errorf("list services: %w", err)
	}
	out := make([]domain.Container, 0, len(list))
	for _, s := range list {
		out = append(out, s.container())
	}
	return out, nil
}

// CompleteService fills in a service event: the stack, labels and image,
// the previous image when an update starts, and why it failed.
func (c *Client) CompleteService(ctx context.Context, e tracker.Event) (tracker.Event, bool, error) {
	var s rawService
	if err := c.getJSON(ctx, fmt.Sprintf(servicePath, url.PathEscape(e.Container.ID)), nil, &s); err != nil {
		if isNotFound(err) {
			return e, false, nil
		}
		return e, false, fmt.Errorf("inspect service %s: %w", e.Container.Name, err)
	}
	state := e.Detail
	e.Container, e.Detail = s.container(), ""
	if s.PreviousSpec != nil {
		e.Previous = stripDigest(s.PreviousSpec.TaskTemplate.ContainerSpec.Image)
	}
	if e.Action == tracker.ActionUpdateFailed && s.UpdateStatus != nil {
		e.Detail = c.failure(ctx, s.UpdateStatus.Message)
		if state == stateRollback {
			e.Detail = "rolled back, " + e.Detail
		}
	}
	return e, true, nil
}

// failure says why an update failed: the exit code of the task Swarm
// blames when there is one, otherwise Swarm's own message.
func (c *Client) failure(ctx context.Context, message string) string {
	m := taskInMessage.FindStringSubmatch(message)
	if m == nil {
		return message
	}
	var task struct {
		Status struct {
			Err             string `json:"Err"`
			ContainerStatus struct {
				ExitCode int `json:"ExitCode"`
			} `json:"ContainerStatus"`
		} `json:"Status"`
	}
	if err := c.getJSON(ctx, fmt.Sprintf(taskPath, m[1]), nil, &task); err != nil {
		return message
	}
	if code := task.Status.ContainerStatus.ExitCode; code != 0 {
		return fmt.Sprintf("exited with code %d", code)
	}
	if task.Status.Err != "" {
		return strings.TrimPrefix(task.Status.Err, "task: ")
	}
	return message
}
