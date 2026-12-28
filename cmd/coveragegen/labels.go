package main

// The "next" label (the dual-build design, decision 6): a route Forward publishes at the primary pin and not at the stable one.
// Only the path keys and methods of api/apis/*.yaml are needed, so they are read line by line rather than with a YAML
// library, which the SDK's module does not require.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/internal/domain/published"
)

var (
	pathLine   = regexp.MustCompile(`^  ["']?(/[^\s"']*?)["']?:\s*$`)
	methodLine = regexp.MustCompile(`^    ["']?(get|put|post|delete|patch|head|options|trace)["']?:`)
)

// operation is one published method and path. keyed marks a path key with a query (…?action=x), one variant of a route.
type operation struct {
	method, path string
	keyed        bool
}

// publishedOperations reads the operations of api/apis/*.yaml at commit.
func publishedOperations(fwd, commit string) ([]operation, error) {
	list, err := exec.Command("git", "-C", fwd, "ls-tree", "--name-only", commit, "api/apis/").Output()
	if err != nil {
		return nil, fmt.Errorf("list api/apis at %s: %w", commit, err)
	}
	var out []operation
	for _, name := range strings.Fields(string(list)) {
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		data, err := exec.Command("git", "-C", fwd, "show", commit+":"+name).Output()
		if err != nil {
			return nil, fmt.Errorf("read %s at %s: %w", name, commit, err)
		}
		inPaths, path, keyed := false, "", false
		for _, raw := range bytes.Split(data, []byte("\n")) {
			line := strings.TrimRight(string(raw), "\r")
			if line != "" && line[0] != ' ' && line[0] != '#' {
				inPaths, path = strings.HasPrefix(line, "paths:"), ""
				continue
			}
			if !inPaths {
				continue
			}
			if m := pathLine.FindStringSubmatch(line); m != nil {
				full, _, _ := strings.Cut(m[1], "#")
				var query string
				path, query, keyed = strings.Cut(full, "?")
				keyed = keyed && query != ""
				continue
			}
			if m := methodLine.FindStringSubmatch(line); m != nil && path != "" {
				out = append(out, operation{strings.ToUpper(m[1]), "/api" + path, keyed})
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no published operation at %s; refusing to label against nothing", commit)
	}
	return out, nil
}

// publishes reports whether ops has the route: a {parameter} segment of the published path matches any segment.
func publishes(ops []operation, method, route string, keyed bool) bool {
	want := strings.Split(route, "/")
next:
	for _, op := range ops {
		have := strings.Split(op.path, "/")
		if op.method != method || len(have) != len(want) || op.keyed && !keyed {
			continue
		}
		for i := range have {
			prefix, _, parameter := strings.Cut(have[i], "{")
			if parameter && !strings.HasPrefix(want[i], prefix) || !parameter && have[i] != want[i] {
				continue next
			}
		}
		return true
	}
	return false
}

// relabel sets each entry's label from where it is published and returns a line per change. A label the root label test
// computed from recorded requests (published, experimental, mixed, unverified) is kept. An unset label becomes published
// when the stable pin has the route; otherwise next when only the primary pin has it (by a path key with no query), and
// preview when neither does.
func relabel(fwd, pinsPath string, endpoints []endpoint) ([]string, error) {
	pins, err := os.ReadFile(pinsPath)
	if err != nil {
		return nil, err
	}
	commits := map[string]string{}
	for _, line := range strings.Split(string(pins), "\n") {
		line, _, _ = strings.Cut(line, "#")
		if name, commit, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			commits[strings.TrimSpace(name)] = strings.TrimSpace(commit)
		}
	}
	ops := map[string][]operation{}
	for _, pin := range []string{"stable", "primary"} {
		if commits[pin] == "" {
			return nil, fmt.Errorf("%s names no %s pin", pinsPath, pin)
		}
		if ops[pin], err = publishedOperations(fwd, commits[pin]); err != nil {
			return nil, err
		}
	}
	var changed []string
	for i, e := range endpoints {
		switch published.Label(e.API) {
		case "", published.LabelPreview, published.LabelNext:
		default:
			continue
		}
		label := published.LabelPreview
		switch {
		case publishes(ops["stable"], e.Method, e.Route, true):
			if e.API == "" {
				label = published.LabelPublished
			}
		case publishes(ops["primary"], e.Method, e.Route, false):
			label = published.LabelNext
		}
		if string(label) != e.API {
			changed = append(changed, fmt.Sprintf("%s %s: %q is %q", e.Method, e.Route, e.API, label))
			endpoints[i].API, endpoints[i].APIExperimental = string(label), false
		}
	}
	return changed, nil
}

// writeLabels writes the entries' labels into the manifest, keeping every other byte.
func writeLabels(path string, manifest []byte, endpoints []endpoint) error {
	results := make([]published.LabelResult, len(endpoints))
	for i, e := range endpoints {
		results[i] = published.LabelResult{Method: e.Method, Route: e.Route, Label: published.Label(e.API), APIExperimental: e.APIExperimental}
	}
	out, err := published.ApplyLabels(manifest, results)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}
