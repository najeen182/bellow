package config

import (
	"errors"
	"fmt"

	"github.com/najeen182/bellow/internal/domain"
)

// Project pins one compose project or Swarm stack to exact targets.
type Project struct {
	Slack   []string `yaml:"slack"`
	Email   []string `yaml:"email"`
	Webhook []string `yaml:"webhook"`
}

// targets maps each channel to the project's pinned targets on it.
func (p Project) targets() domain.Allowlists {
	return domain.Allowlists{domain.ChannelSlack: p.Slack, domain.ChannelEmail: p.Email, domain.ChannelWebhook: p.Webhook}
}

// empty reports whether the project pins no channel at all.
func (p Project) empty() bool {
	return p.Slack == nil && p.Email == nil && p.Webhook == nil
}

// Policy returns the allow lists and the pinned projects.
func (c Config) Policy() domain.Policy {
	p := domain.Policy{Global: c.Allowlists()}
	if len(c.Projects) == 0 {
		return p
	}
	p.Projects = map[string]domain.Allowlists{}
	for name, project := range c.Projects {
		p.Projects[name] = project.targets()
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
		if project.empty() {
			return fmt.Errorf("projects.%s: list slack, email or webhook targets", name)
		}
		if err := c.checkWebhooksExist(name, project.Webhook); err != nil {
			return err
		}
		for channel, list := range project.targets() {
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

// checkWebhooksExist catches a pinned webhook missing from webhooks, which
// the allow lists can't: without any webhooks there is no list to check.
func (c Config) checkWebhooksExist(project string, names []string) error {
	for _, name := range names {
		if _, ok := c.Webhooks[name]; !ok {
			return fmt.Errorf("projects.%s.webhook: %q is not in webhooks", project, name)
		}
	}
	return nil
}
