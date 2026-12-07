package domain

// Container is what bellow knows about one container of a compose service.
type Container struct {
	ID      string
	Name    string
	Project string
	Service string
	// Image is the reference as deployed, e.g. "nginx:1.27.5-alpine".
	Image   string
	ImageID string
	// ConfigHash is set by Compose and changes with the service definition.
	ConfigHash     string
	HasHealthcheck bool
	// Labels holds only the bellow.* labels, which say who to notify.
	Labels map[string]string
	// Swarm marks a Swarm service, standing in for its containers.
	Swarm bool
}

// Key identifies the service the container belongs to.
func (c Container) Key() string {
	return c.Project + "/" + c.Service
}

// SameDeploy reports whether c runs the same image and service definition
// as other, so recreating it is not a new rollout.
func (c Container) SameDeploy(other Container) bool {
	return c.ImageID == other.ImageID && c.ConfigHash == other.ConfigHash
}
