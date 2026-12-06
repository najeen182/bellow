package domain

import "strings"

// ShortImage drops the registry and path, so
// "registry.example.com:5005/team/app:1.2" becomes "app:1.2".
func ShortImage(ref string) string {
	ref, _, _ = strings.Cut(ref, "@")
	return ref[strings.LastIndex(ref, "/")+1:]
}
