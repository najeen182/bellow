package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

const taskStateComplete = "complete"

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
// there is one, otherwise Swarm's own message.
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
	case status.ContainerStatus.ExitCode != 0:
		return fmt.Sprintf("exited with code %d", status.ContainerStatus.ExitCode)
	case status.Err != "":
		return strings.TrimPrefix(status.Err, "task: ")
	case status.State == taskStateComplete:
		return domain.DetailFinishedEarly
	default:
		return message
	}
}
