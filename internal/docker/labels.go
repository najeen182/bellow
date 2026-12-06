package docker

import "github.com/najeen182/bellow/internal/domain"

// Labels and attributes Docker Compose puts on containers and events.
const (
	labelProject    = "com.docker.compose.project"
	labelService    = "com.docker.compose.service"
	labelImageID    = "com.docker.compose.image"
	labelConfigHash = "com.docker.compose.config-hash"
	attrName        = "name"
	attrImage       = "image"
	attrExitCode    = "exitCode"
)

// fromLabels builds a Container from compose labels. ok is false when the
// container was not started by Compose.
func fromLabels(id string, labels map[string]string) (domain.Container, bool) {
	c := domain.Container{
		ID:         id,
		Name:       labels[attrName],
		Project:    labels[labelProject],
		Service:    labels[labelService],
		Image:      labels[attrImage],
		ImageID:    labels[labelImageID],
		ConfigHash: labels[labelConfigHash],
	}
	return c, c.Project != "" && c.Service != ""
}
