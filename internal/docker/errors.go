package docker

import (
	"errors"
	"fmt"
	"net/http"
)

// StatusError is a non-200 answer from Docker or the socket proxy.
type StatusError struct {
	Path   string
	Status string
	Code   int
}

func (e *StatusError) Error() string {
	if e.Code == http.StatusForbidden {
		return fmt.Sprintf("%s: docker answered %s; allow it in the socket proxy", e.Path, e.Status)
	}
	return fmt.Sprintf("%s: docker answered %s", e.Path, e.Status)
}

// isNotFound reports whether err means the container no longer exists.
func isNotFound(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Code == http.StatusNotFound
}
