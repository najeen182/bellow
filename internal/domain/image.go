package domain

import "strings"

// ShortImage drops the registry and path, so
// "registry.example.com:5005/team/app:1.2" becomes "app:1.2".
func ShortImage(ref string) string {
	ref, _, _ = strings.Cut(ref, "@")
	return ref[strings.LastIndex(ref, "/")+1:]
}

// SplitImage splits a reference into repository and tag, dropping any
// digest. The tag is empty when the reference has none.
func SplitImage(ref string) (repository, tag string) {
	ref, _, _ = strings.Cut(ref, "@")
	slash, colon := strings.LastIndex(ref, "/"), strings.LastIndex(ref, ":")
	if colon > slash {
		return ref[:colon], ref[colon+1:]
	}
	return ref, ""
}
