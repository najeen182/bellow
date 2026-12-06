package notify

import (
	"fmt"
	"strconv"

	"github.com/najeen182/bellow/internal/domain"
)

const clockLayout = "15:04:05"

// view is what an update says, before Slack or email formatting: a title,
// a context line, the reason when degraded, a row per service and a footer.
type view struct {
	status   domain.Status
	timedOut bool
	title    string
	context  []string
	reason   string
	rows     []row
	started  string
	finished string
	// logs names the container to look at when something went wrong.
	logs string
}

func newView(m Message) view {
	r := m.Rollout
	v := view{status: r.Status, timedOut: r.TimedOut(), started: r.Started.Format(clockLayout)}
	project, took := clip(r.Project), domain.FormatDuration(r.Duration(m.At))
	v.context = []string{clip(m.Server)}
	switch r.Status {
	case domain.StatusHealthy:
		v.title = "Deployed " + project
		v.context = append(v.context, "took "+took, plural(len(r.Changes), "service"))
	case domain.StatusDegraded:
		v.title = "Degraded: " + project
		v.context = append(v.context, "after "+took)
		v.reason = clip(r.Reason)
		v.logs = logsFor(r)
	default:
		v.title = "Deploying " + project
		v.context = append(v.context, "running "+took, fmt.Sprintf("%d of %d ready", r.Ready(), len(r.Changes)))
	}
	if r.Status != domain.StatusProgressing {
		v.finished = r.Finished.Format(clockLayout)
	}
	for _, c := range r.Changes {
		v.rows = append(v.rows, newRow(c))
	}
	return v
}

// logsFor picks the container to point people at: the first that failed,
// or for a timeout the first that is not ready.
func logsFor(r domain.Rollout) string {
	for _, want := range []domain.Phase{domain.PhaseFailed, domain.PhaseStarting} {
		for _, c := range r.Changes {
			if c.Phase == want && c.Container != "" {
				return clip(c.Container)
			}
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
