// Package docker reads the Docker Engine API: the event stream, the
// container list and container inspect. It never changes anything, so it
// works behind a socket proxy that only allows reads.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// DefaultHost is used when neither the config nor DOCKER_HOST names one.
const DefaultHost = "unix:///var/run/docker.sock"

const (
	// unixBaseURL is a placeholder host; requests go to the socket.
	unixBaseURL      = "http://docker"
	headerTimeout    = 15 * time.Second
	requestTimeout   = 15 * time.Second
	maxResponseBytes = 16 << 20
)

// Client talks to one Docker daemon.
type Client struct {
	http    *http.Client
	baseURL string
}

// New accepts unix://, tcp://, http:// and https:// hosts. The HTTP client
// has no overall timeout because the event stream stays open; single
// requests use requestTimeout instead.
func New(host string) (*Client, error) {
	u, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("parse docker host %q: %w", host, err)
	}
	transport := &http.Transport{ResponseHeaderTimeout: headerTimeout}
	c := &Client{http: &http.Client{Transport: transport}}
	switch u.Scheme {
	case "unix":
		var dialer net.Dialer
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", u.Path)
		}
		c.baseURL = unixBaseURL
	case "tcp":
		c.baseURL = "http://" + u.Host
	case "http", "https":
		c.baseURL = u.Scheme + "://" + u.Host
	default:
		return nil, fmt.Errorf("docker host %q: use unix://, tcp://, http:// or https://", host)
	}
	return c, nil
}

// get sends a GET and returns the body when Docker answers 200.
func (c *Client) get(ctx context.Context, path string, query url.Values) (io.ReadCloser, error) {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, &StatusError{Path: path, Status: resp.Status, Code: resp.StatusCode}
	}
	return resp.Body, nil
}

// getJSON fetches path and decodes it into v.
func (c *Client) getJSON(ctx context.Context, path string, query url.Values, v any) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	body, err := c.get(ctx, path, query)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	return json.NewDecoder(io.LimitReader(body, maxResponseBytes)).Decode(v)
}

// filters encodes Docker's filters query parameter.
func filters(f map[string][]string) url.Values {
	data, _ := json.Marshal(f) // a map of string slices always encodes
	return url.Values{"filters": {string(data)}}
}
