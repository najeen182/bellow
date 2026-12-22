package docker

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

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
// the previous image when an update starts, and why it failed. An update
// that only paused because a one-off job finished counts as completed.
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
		if e.Paused && e.Detail == domain.DetailFinishedEarly {
			e.Action, e.Detail, e.Paused = tracker.ActionUpdateCompleted, "", false
		}
	}
	return e, true, nil
}
