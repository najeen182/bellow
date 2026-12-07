package config

import (
	"errors"
	"fmt"

	"github.com/najeen182/bellow/internal/domain"
)

// Project pins one compose project or Swarm stack to exact targets.
type Project struct {
	Slack []string `yaml:"slack"`
	Email []string `yaml:"email"`
}

// Policy returns the allow lists and the pinned projects.
func (c Config) Policy() domain.Policy {
	p := domain.Policy{Global: c.Allowlists()}
	if len(c.Projects) == 0 {
		return p
	}
	p.Projects = map[string]domain.Allowlists{}
	for name, project := range c.Projects {
		p.Projects[name] = domain.Allowlists{domain.ChannelSlack: project.Slack, domain.ChannelEmail: project.Email}
	}
	return p
}

// validateProjects checks every pinned target, including against the
// global allow lists, so a pin that could never be used is caught at
// startup.
func (c Config) validateProjects() error {
	global := c.Allowlists()
	for name, project := range c.Projects {
		if name == "" {
			return errors.New("projects: a project needs a name")
		}
		if project.Slack == nil && project.Email == nil {
			return fmt.Errorf("projects.%s: list slack or email targets", name)
		}
		targets := map[string][]string{domain.ChannelSlack: project.Slack, domain.ChannelEmail: project.Email}
		for channel, list := range targets {
			if err := checkPinned(fmt.Sprintf("projects.%s.%s", name, channel), channel, list, global); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkPinned(field, channel string, targets []string, global domain.Allowlists) error {
	for _, target := range targets {
		if !domain.ValidTarget(channel, target) {
			return fmt.Errorf("%s: %q is not a valid %s target", field, target, channel)
		}
		if !global.Allows(channel, target) {
			return fmt.Errorf("%s: %q is outside the global allow list", field, target)
		}
	}
	return nil
}
