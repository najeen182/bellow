package tracker

import (
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// Options control when rollouts are announced and finished.
type Options struct {
	domain.Timing
	// AnnounceAfter delays the progressing notice, so quick rollouts only
	// send their result and services recreated together share one notice.
	AnnounceAfter time.Duration
}

// Emit receives a copy of a rollout whenever it is announced or finished.
type Emit func(domain.Rollout)

// Tracker follows the services of every compose project.
type Tracker struct {
	opts   Options
	emit   Emit
	seen   map[string]domain.Container
	active map[string]*domain.Rollout
	// recovering holds degraded Swarm rollouts that may still come good.
	recovering map[string]*domain.Rollout
}

// New returns a Tracker that reports through emit.
func New(opts Options, emit Emit) *Tracker {
	return &Tracker{
		opts:   opts,
		emit:   emit,
		seen:   map[string]domain.Container{},
		active: map[string]*domain.Rollout{},

		recovering: map[string]*domain.Rollout{},
	}
}

// Baseline records the containers that already run, so starting bellow does
// not report every service as new.
func (t *Tracker) Baseline(containers []domain.Container) {
	for _, c := range containers {
		t.seen[c.Key()] = c
	}
}

// Handle applies one event, then checks whether anything finished.
func (t *Tracker) Handle(e Event) {
	switch e.Action {
	case ActionCreate:
		t.created(e)
	case ActionUpdateStarted:
		t.updateStarted(e)
	case ActionTasksRunning, ActionTasksDown:
		t.tasksChecked(e)
	default:
		if change := t.changeFor(e.Container); change != nil {
			apply(change, e)
		}
	}
	t.Tick(e.Time)
}
