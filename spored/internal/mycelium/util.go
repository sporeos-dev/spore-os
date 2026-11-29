package mycelium

import "strings"

// origin, requester, actor
func deconstructOrigin(origin string) (string, string, string) {
	actor, requester, delegated := strings.Cut(origin, ":")
	if !delegated {
		requester = origin
	}
	return origin, requester, actor
}
