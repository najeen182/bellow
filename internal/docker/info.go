package docker

import "context"

const infoPath = "/info"

// rawInfo is the part of GET /info that says what the node is in a Swarm.
type rawInfo struct {
	Swarm struct {
		ControlAvailable bool `json:"ControlAvailable"`
	} `json:"Swarm"`
}

// knownNotManager reports whether Docker says this node is not a Swarm
// manager, so there are no services to list. When /info can't be read,
// such as behind a socket proxy that doesn't allow INFO, it reports false
// and the caller asks for the services anyway.
func (c *Client) knownNotManager(ctx context.Context) bool {
	var info rawInfo
	if err := c.getJSON(ctx, infoPath, nil, &info); err != nil {
		return false
	}
	return !info.Swarm.ControlAvailable
}
