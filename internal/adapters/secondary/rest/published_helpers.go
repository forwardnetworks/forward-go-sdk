package rest

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// requiredSegment trims an identifier that names one path segment and escapes it, refusing one that is empty or only
// whitespace so the request never collapses onto the collection route above it.
func requiredSegment(what, value string) (string, error) {
	if value = strings.TrimSpace(value); value == "" {
		return "", fmt.Errorf("forward: %s is required", what)
	}
	return url.PathEscape(value), nil
}

// requiredNames trims a selection of names and refuses an empty selection or an empty name in it. A selective removal sends
// exactly what it was given, so an omission can never widen into removing everything.
func requiredNames(what string, names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, fmt.Errorf("forward: at least one %s is required", what)
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		if name = strings.TrimSpace(name); name == "" {
			return nil, fmt.Errorf("forward: an empty %s in the list", what)
		}
		out = append(out, name)
	}
	return out, nil
}

// optionalNames trims a list that may be empty, refusing only an empty name in it.
func optionalNames(what string, names []string) ([]string, error) {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if name = strings.TrimSpace(name); name == "" {
			return nil, fmt.Errorf("forward: an empty %s in the list", what)
		}
		out = append(out, name)
	}
	return out, nil
}

// refuseEmptyReplacement is the guard of every whole-collection replacement: an empty or nil collection removes everything, so
// it is sent only when the caller says that is the intent.
func refuseEmptyReplacement(n int, allowEmpty bool, what string) error {
	if n == 0 && !allowEmpty {
		return errors.New("forward: an empty list removes every " + what + "; pass allowEmpty to mean that")
	}
	return nil
}

// withQuery appends a non-empty query to path.
func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}
