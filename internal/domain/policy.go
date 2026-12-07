package domain

import "slices"

// Policy is everything the operator says about where labels may send.
// Global applies to every project. Projects pins some projects to exact
// targets, because anyone who can create a container can give it any
// project's compose labels and add their own target to that project.
type Policy struct {
	Global Allowlists
	// Projects maps a project to the exact targets it may send to, per
	// channel. A listed project sends nowhere else, not even on a channel
	// it doesn't list.
	Projects map[string]Allowlists
}

// Allows reports whether labels in project may send to target on channel.
func (p Policy) Allows(project, channel, target string) bool {
	if !p.Global.Allows(channel, target) {
		return false
	}
	pinned, listed := p.Projects[project]
	if !listed {
		return true
	}
	want := allowKey(target)
	return slices.ContainsFunc(pinned[channel], func(entry string) bool { return allowKey(entry) == want })
}
