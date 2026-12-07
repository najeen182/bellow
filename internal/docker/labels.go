package docker

import (
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

// Labels and attributes Docker Compose puts on containers and events.
const (
	labelProject    = "com.docker.compose.project"
	labelService    = "com.docker.compose.service"
	labelImageID    = "com.docker.compose.image"
	labelConfigHash = "com.docker.compose.config-hash"
	labelOneOff     = "com.docker.compose.oneoff"
	oneOff          = "True"
	attrName        = "name"
	attrImage       = "image"
	attrExitCode    = "exitCode"
)

// fromLabels builds a Container from compose labels. ok is false when the
// container was not started by Compose, or is a one-off from
// "docker compose run", which is a task rather than a deploy.
func fromLabels(id string, labels map[string]string) (domain.Container, bool) {
	c := domain.Container{
		ID:         id,
		Name:       labels[attrName],
		Project:    labels[labelProject],
		Service:    labels[labelService],
		Image:      labels[attrImage],
		ImageID:    labels[labelImageID],
		ConfigHash: labels[labelConfigHash],
		Labels:     bellowLabels(labels),
	}
	return c, c.Project != "" && c.Service != "" && labels[labelOneOff] != oneOff
}

// bellowLabels keeps only the labels bellow reads, so a container with
// hundreds of labels costs nothing to remember.
func bellowLabels(labels map[string]string) map[string]string {
	var out map[string]string
	for key, value := range labels {
		if !strings.HasPrefix(key, domain.LabelPrefix) {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[key] = value
	}
	return out
}
