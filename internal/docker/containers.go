package docker

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	containersPath = "/containers/json"
	inspectPath    = "/containers/%s/json"
	// healthNone is how an image's health check is switched off.
	healthNone = "NONE"
)

// Containers lists every compose container, running or not.
func (c *Client) Containers(ctx context.Context) ([]domain.Container, error) {
	query := filters(map[string][]string{"label": {labelProject}})
	query.Set("all", "1")
	var list []struct {
		ID      string            `json:"Id"`
		Image   string            `json:"Image"`
		ImageID string            `json:"ImageID"`
		Labels  map[string]string `json:"Labels"`
	}
	if err := c.getJSON(ctx, containersPath, query, &list); err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	out := make([]domain.Container, 0, len(list))
	for _, item := range list {
		ct, ok := fromLabels(item.ID, item.Labels)
		if !ok {
			continue
		}
		ct.Image, ct.ImageID = item.Image, item.ImageID
		out = append(out, ct)
	}
	return out, nil
}

// Inspect fills in what events leave out: the image ID and whether the
// container has a health check. found is false when the container is gone.
func (c *Client) Inspect(ctx context.Context, ct domain.Container) (full domain.Container, found bool, err error) {
	var info struct {
		Image  string `json:"Image"`
		Config struct {
			Healthcheck *struct {
				Test []string `json:"Test"`
			} `json:"Healthcheck"`
		} `json:"Config"`
	}
	path := fmt.Sprintf(inspectPath, url.PathEscape(ct.ID))
	if err := c.getJSON(ctx, path, nil, &info); err != nil {
		if isNotFound(err) {
			return ct, false, nil
		}
		return ct, false, fmt.Errorf("inspect %s: %w", ct.Name, err)
	}
	ct.ImageID = info.Image
	hc := info.Config.Healthcheck
	ct.HasHealthcheck = hc != nil && len(hc.Test) > 0 && !strings.EqualFold(hc.Test[0], healthNone)
	return ct, true, nil
}
