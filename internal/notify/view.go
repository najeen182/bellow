package notify

import (
	"fmt"
	"strconv"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// view is what an update says, before Slack or email formatting: a title,
// a context line, the reason when degraded, a row per service and a footer.
type view struct {
	status   domain.Status
	timedOut bool
	title    string
	context  []string
	reason   string
	rows     []row
	started  time.Time
	// finished is zero while the rollout is still going.
	finished time.Time
	// logs is the command that shows what went wrong.
	logs string
}

func newView(m Message) view {
	r := m.Rollout
	v := view{status: r.Status, timedOut: r.TimedOut(), started: r.Started}
	project, took := clip(r.Project), domain.FormatDuration(r.Duration(m.At))
	v.context = []string{clip(m.Server)}
	switch {
	case r.Status == domain.StatusHealthy:
		v.title = healthyTitle(r) + project
		v.context = append(v.context, "took "+took, plural(len(r.Changes), "service"))
	case r.Status == domain.StatusDegraded:
		v.title = "Degraded: " + project
		v.context = append(v.context, "after "+took)
		v.reason = clip(r.Reason)
		v.logs = logsFor(r)
	default:
		v.title = "Deploying " + project
		v.context = append(v.context, "running "+took, fmt.Sprintf("%d of %d ready", r.Ready(), len(r.Changes)))
	}
	if r.Status != domain.StatusProgressing {
		v.finished = r.Finished
	}
	for _, c := range r.Changes {
		v.rows = append(v.rows, newRow(c))
	}
	return v
}

// healthyTitle tells a rollout that came up after failing from one that
// went smoothly.
func healthyTitle(r domain.Rollout) string {
	if r.Recovered {
		return "Recovered "
	}
	return "Deployed "
}

// logsFor points people at the first service that failed, or for a
// timeout the first that is not ready.
func logsFor(r domain.Rollout) string {
	for _, want := range []domain.Phase{domain.PhaseFailed, domain.PhaseStarting} {
		for _, c := range r.Changes {
			if c.Phase != want || c.Container == "" {
				continue
			}
			if c.Swarm {
				return "docker service logs " + clip(c.Container)
			}
			return "docker logs " + clip(c.Container)
		}
	}
	return ""
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}
