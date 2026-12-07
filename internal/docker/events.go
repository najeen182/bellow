package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/najeen182/bellow/internal/tracker"
)

const eventsPath = "/events"

// watchedActions are the events bellow asks Docker for: container events
// and Swarm service updates. Docker matches health_status against
// "health_status: healthy" and the like.
var watchedActions = []string{"create", "start", "die", "health_status", actionUpdate}

// rawEvent is the part of a Docker event bellow reads.
type rawEvent struct {
	Type   string `json:"Type"`
	Action string `json:"Action"`
	Actor  struct {
		ID         string            `json:"ID"`
		Attributes map[string]string `json:"Attributes"`
	} `json:"Actor"`
	TimeNano int64 `json:"timeNano"`
}

// Events streams compose container events from since until ctx ends or the
// stream breaks, calling fn for each. It returns the time of the last event
// so a caller can resume from there.
func (c *Client) Events(ctx context.Context, since time.Time, fn func(tracker.Event)) (time.Time, error) {
	query := filters(map[string][]string{"type": {"container", typeService}, "event": watchedActions})
	query.Set("since", sinceParam(since))
	body, err := c.get(ctx, eventsPath, query)
	if err != nil {
		return since, fmt.Errorf("watch events: %w", err)
	}
	defer func() { _ = body.Close() }()

	dec := json.NewDecoder(body)
	for {
		var raw rawEvent
		if err := dec.Decode(&raw); err != nil {
			return since, fmt.Errorf("read events: %w", err)
		}
		since = time.Unix(0, raw.TimeNano)
		if e, ok := toEvent(raw); ok {
			fn(e)
		}
	}
}

func toEvent(raw rawEvent) (tracker.Event, bool) {
	if raw.Type == typeService {
		return serviceEvent(raw)
	}
	ct, ok := fromLabels(raw.Actor.ID, raw.Actor.Attributes)
	if !ok || raw.Action == actionUpdate {
		return tracker.Event{}, false
	}
	code, _ := strconv.Atoi(raw.Actor.Attributes[attrExitCode]) // absent except on die
	return tracker.Event{
		Action:    tracker.Action(raw.Action),
		Container: ct,
		ExitCode:  code,
		Time:      time.Unix(0, raw.TimeNano),
	}, true
}

// sinceParam asks for events strictly after t, in Docker's
// "seconds.nanoseconds" form, so resuming does not replay the last one.
func sinceParam(t time.Time) string {
	t = t.Add(time.Nanosecond)
	return fmt.Sprintf("%d.%09d", t.Unix(), t.Nanosecond())
}
