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

// Event is one container event. Container is filled in fully for create
// events; for the others only ID and Project are needed.
type Event struct {
	Action    Action
	Container domain.Container
	ExitCode  int
	Time      time.Time
}
