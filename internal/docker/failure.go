package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	taskStateComplete = "complete"
	taskErrPrefix     = "task: "
	// taskErrExit is how Swarm words a plain non-zero exit, which the exit
	// code says better.
	taskErrExit = taskErrPrefix + "non-zero exit"
)

// rawTaskStatus is the part of a task that says how it ended.
type rawTaskStatus struct {
	Status struct {
		State           string `json:"State"`
		Err             string `json:"Err"`
		ContainerStatus struct {
			ExitCode int `json:"ExitCode"`
		} `json:"ContainerStatus"`
	} `json:"Status"`
}

// failure says why an update failed: how the task Swarm blames ended when
// there is one, otherwise Swarm's own message. A task error other than a
// plain non-zero exit comes first: a container that never started exits
// with 128, and only the error says why.
func (c *Client) failure(ctx context.Context, message string) string {
	m := taskInMessage.FindStringSubmatch(message)
	if m == nil {
		return message
	}
	var task rawTaskStatus
	if err := c.getJSON(ctx, fmt.Sprintf(taskPath, m[1]), nil, &task); err != nil {
		return message
	}
	status := task.Status
	switch {
	case status.Err != "" && !strings.HasPrefix(status.Err, taskErrExit):
		return strings.TrimPrefix(status.Err, taskErrPrefix)
	case status.ContainerStatus.ExitCode != 0:
		return fmt.Sprintf("exited with code %d", status.ContainerStatus.ExitCode)
	case status.State == taskStateComplete:
		return domain.DetailFinishedEarly
	default:
		return message
	}
}
