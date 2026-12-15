package domain

import (
	"maps"
	"slices"
	"time"
)

// Change is one service being replaced as part of a rollout.
type Change struct {
	Service string
	// From is the previous image, empty for a service that is new.
	From        string
	To          string
	ContainerID string
	// Container is the container's name, for pointing people at its logs.
	Container      string
	HasHealthcheck bool
	// Redeploy is set when the service was recreated with the same image
	// and definition, e.g. a forced redeploy.
	Redeploy bool
	// Swarm marks a Swarm service; Swarm decides when its update is done.
	Swarm bool
	Phase Phase
	// Paused marks a Swarm update that paused on a failure, which the
	// service may still recover from.
	Paused bool
	// Detail says why a service failed, e.g. "exited with code 1".
	Detail       string
	RunningSince time.Time
}

// Rollout is every service of one compose project that changed together.
type Rollout struct {
	Project  string
	Started  time.Time
	Finished time.Time
	Status   Status
	Reason   string
	Changes  []Change
	// Announced is set once the progressing notice has gone out.
	Announced bool
	// Recovered marks a degraded rollout whose services came up later.
	Recovered bool
	// LabelSets holds the bellow.* labels of each service in the project.
	LabelSets []map[string]string
}

// Clone returns a copy that shares nothing with r.
func (r *Rollout) Clone() Rollout {
	c := *r
	c.Changes = slices.Clone(r.Changes)
	c.LabelSets = make([]map[string]string, 0, len(r.LabelSets))
	for _, set := range r.LabelSets {
		c.LabelSets = append(c.LabelSets, maps.Clone(set))
	}
	return c
}

// Change returns the change for service, or nil.
func (r *Rollout) Change(service string) *Change {
	for i := range r.Changes {
		if r.Changes[i].Service == service {
			return &r.Changes[i]
		}
	}
	return nil
}

// ChangeFor returns the change whose current container is id, or nil.
func (r *Rollout) ChangeFor(id string) *Change {
	for i := range r.Changes {
		if r.Changes[i].ContainerID == id {
			return &r.Changes[i]
		}
	}
	return nil
}

// Key identifies this rollout among others of the same project.
func (r *Rollout) Key() string {
	return r.Project + "@" + r.Started.Format(time.RFC3339Nano)
}

// Duration is how long the rollout took, or has taken so far at now.
func (r *Rollout) Duration(now time.Time) time.Duration {
	if !r.Finished.IsZero() {
		now = r.Finished
	}
	return now.Sub(r.Started).Round(time.Second)
}
