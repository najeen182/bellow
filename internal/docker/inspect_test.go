package docker

import (
	"context"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func TestInspect(t *testing.T) {
	c := fakeDocker(t)
	ctx := context.Background()
	var ct domain.Container
	ct.ID = "c9"
	full, found, err := c.Inspect(ctx, ct)
	if err != nil || !found || !full.HasHealthcheck {
		t.Errorf("c9: %+v %v %v", full, found, err)
	}
	ct.ID = "nohc"
	if full, _, _ := c.Inspect(ctx, ct); full.HasHealthcheck {
		t.Error("NONE health check counted")
	}
	ct.ID = "gone"
	if _, found, err := c.Inspect(ctx, ct); found || err != nil {
		t.Errorf("gone container: found=%v err=%v", found, err)
	}
}

func TestNewRejectsUnknownScheme(t *testing.T) {
	if _, err := New("ssh://host"); err == nil {
		t.Error("ssh:// accepted")
	}
}
