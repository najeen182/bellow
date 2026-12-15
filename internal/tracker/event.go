// Package tracker turns container events into rollouts and decides when a
// rollout has finished. It keeps no locks: call it from one goroutine.
package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// Action is what happened to a container.
type Action string

// Actions bellow reacts to. They match Docker's event actions.
const (
	ActionCreate    Action = "create"
	ActionStart     Action = "start"
	ActionDie       Action = "die"
	ActionHealthy   Action = "health_status: healthy"
	ActionUnhealthy Action = "health_status: unhealthy"
)

// Actions for Swarm service updates. They are bellow's own names, mapped
// from the service's update state.
const (
	ActionUpdateStarted   Action = "swarm update started"
	ActionUpdateCompleted Action = "swarm update completed"
	ActionUpdateFailed    Action = "swarm update failed"
)

// Actions for checks of a paused Swarm service: whether all of its tasks
// run the new version.
const (
	ActionTasksRunning Action = "swarm tasks running"
	ActionTasksDown    Action = "swarm tasks down"
)

// Event is one container event. Container is filled in fully for create
// events; for the others only ID and Project are needed.
type Event struct {
	Action    Action
	Container domain.Container
	ExitCode  int
	// Previous is the image a Swarm service is updated from.
	Previous string
	// Detail says why a Swarm update failed.
	Detail string
	// Paused is set when Swarm paused the update instead of rolling back.
	Paused bool
	Time   time.Time
}
