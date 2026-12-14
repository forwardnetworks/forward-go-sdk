package published

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Label is the value of a coverage manifest entry's "api" field.
type Label string

const (
	// LabelPublished: every counted request matches a published operation, none of them Experimental.
	LabelPublished Label = "published"
	// LabelExperimental: every counted request matches a published operation, and at least one matched operation is
	// Experimental.
	LabelExperimental Label = "experimental"
	// LabelPreview: no counted request matches a published operation.
	LabelPreview Label = "preview"
	// LabelMixed: some counted requests match a published operation and some do not.
	LabelMixed Label = "mixed"
	// LabelUnverified: no request could be recorded; the entry is listed in testdata/label_unrecorded.txt.
	LabelUnverified Label = "unverified"
	// LabelNext: the route is in Forward's published files at the primary pin and not at the stable pin. It is decided by
	// cmd/coveragegen from both pins' files; this package's request labels only know the stable pin's.
	LabelNext Label = "next"
)

// LabelOf computes the label of a set of counted requests (see Counted): none gives LabelUnverified; otherwise
// published, experimental, preview or mixed as the constants say, a request counting as matched when Match(ops, request)
// is not empty and as Experimental when any operation Match returns is. The order of counted does not matter.
func LabelOf(ops []Operation, counted []Request) Label {
	if len(counted) == 0 {
		return LabelUnverified
	}
	matched, unmatched, experimental := 0, 0, false
	for _, r := range counted {
		m := Match(ops, r)
		if len(m) == 0 {
			unmatched++
			continue
		}
		matched++
		for _, op := range m {
			experimental = experimental || op.Experimental
		}
	}
	switch {
	case matched == 0:
		return LabelPreview
	case unmatched > 0:
		return LabelMixed
	case experimental:
		return LabelExperimental
	default:
		return LabelPublished
	}
}

// IncludesExperimental reports whether any counted request matches an Experimental operation. COVERAGE.md marks a mixed
// entry for which it holds.
func IncludesExperimental(ops []Operation, counted []Request) bool {
	for _, r := range counted {
		for _, op := range Match(ops, r) {
			if op.Experimental {
				return true
			}
		}
	}
	return false
}

// Entry is one entry of coverage_manifest.json as the label check reads it.
type Entry struct {
	Method  string
	Route   string
	Symbols []string
	// API is the entry's "api" field; empty when the field is missing.
	API Label
	// APIExperimental is the entry's "api_experimental" field: true on a mixed entry whose counted requests include an
	// Experimental operation, and absent (false) on every other entry.
	APIExperimental bool
}

// Recorded is one request recorded for a manifest symbol.
type Recorded struct {
	Symbol  string
	Request Request
	// Table is true for a request produced by a call from the argument table (including its scripted later requests),
	// false for a wire-golden request (testdata/wire_golden.txt and wire_golden_added.txt).
	Table bool
}

// Counted returns the requests that decide e's label: every request in recorded whose Symbol is one of e.Symbols and
// that falls on e's method and route (OnRoute), except a wire-golden request (Table false) of a symbol in tabled (the
// symbols that have an argument-table entry) for which PlaceholderOnly(ops, request) holds. Argument-table requests are
// always counted. The result keeps the order of recorded.
func Counted(ops []Operation, e Entry, recorded []Recorded, tabled map[string]bool) []Request {
	var out []Request
	for _, r := range recorded {
		if !contains(e.Symbols, r.Symbol) || !OnRoute(e.Method, e.Route, r.Request) {
			continue
		}
		if !r.Table && tabled[r.Symbol] && PlaceholderOnly(ops, r.Request) {
			continue
		}
		out = append(out, r.Request)
	}
	return out
}

// LabelResult is the computed label of one manifest entry.
type LabelResult struct {
	Method          string
	Route           string
	Label           Label
	APIExperimental bool // Label is mixed and IncludesExperimental holds
}

// EvaluateLabels computes every entry's label from Counted and LabelOf, and returns the results in the order of entries
// with the problems, sorted by Subject then Detail. Each problem's Subject is "<METHOD> <route>" and its Label the
// computed label. It reports:
//   - an entry whose API is missing or differs from the computed label, or whose APIExperimental differs;
//   - an entry with no counted request that is not in unrecorded, and an entry in unrecorded that has a counted request;
//   - an unrecorded line with an empty reason, and one naming no entry of entries;
//   - a wire-golden request of a symbol not in tabled that carries the placeholder, in any letter case, for a query
//     parameter that on its method and path is part of an operation's key or has listed allowed values (that symbol
//     needs an argument-table entry).
//
// It never changes entries; ApplyLabels writes the results.
func EvaluateLabels(ops []Operation, entries []Entry, recorded []Recorded, tabled map[string]bool, unrecorded []Unrecorded) ([]LabelResult, []Problem) {
	var problems []Problem
	listed := map[[2]string]bool{}
	for _, u := range unrecorded {
		listed[[2]string{u.Method, u.Route}] = true
	}
	known := map[[2]string]bool{}
	results := make([]LabelResult, 0, len(entries))
	for _, e := range entries {
		subject := e.Method + " " + e.Route
		k := [2]string{e.Method, e.Route}
		known[k] = true
		counted := Counted(ops, e, recorded, tabled)
		label := LabelOf(ops, counted)
		// ops is the stable pin's, so a next route reads as preview here; "cmd/coveragegen -check" verifies the next.
		if label == LabelPreview && e.API == LabelNext {
			label = LabelNext
		}
		exp := label == LabelMixed && IncludesExperimental(ops, counted)
		results = append(results, LabelResult{Method: e.Method, Route: e.Route, Label: label, APIExperimental: exp})
		add := func(detail string) {
			problems = append(problems, Problem{Subject: subject, Label: label, Detail: detail})
		}
		switch {
		case e.API == "":
			add("the entry has no api field; run the label test with -update-api-labels")
		case e.API != label:
			add(fmt.Sprintf("api is %s, but its recorded requests make it %s; run the label test with -update-api-labels", e.API, label))
		}
		if e.APIExperimental != exp {
			add(fmt.Sprintf("api_experimental is %v, want %v", e.APIExperimental, exp))
		}
		switch {
		case len(counted) == 0 && !listed[k]:
			add("no request was recorded for it and it is not listed in testdata/label_unrecorded.txt; record one (an argument-table entry or a wire golden) or list it with a reason")
		case len(counted) > 0 && listed[k]:
			add(fmt.Sprintf("listed in testdata/label_unrecorded.txt, but %d requests were recorded for it; remove the line", len(counted)))
		}
		for _, r := range recorded {
			if r.Table || tabled[r.Symbol] || !contains(e.Symbols, r.Symbol) || !OnRoute(e.Method, e.Route, r.Request) {
				continue
			}
			if len(placeholderNames(ops, r.Request)) > 0 {
				target := r.Request.Path
				if r.Request.RawQuery != "" {
					target += "?" + r.Request.RawQuery
				}
				add(fmt.Sprintf("%s's wire-golden request %s %s carries the placeholder %s for a key or value-restricted parameter; give %s an argument-table entry",
					r.Symbol, r.Request.Method, target, Placeholder, r.Symbol))
			}
		}
	}
	for _, u := range unrecorded {
		subject := u.Method + " " + u.Route
		if !known[[2]string{u.Method, u.Route}] {
			problems = append(problems, Problem{Subject: subject, Detail: "listed in testdata/label_unrecorded.txt, but no coverage_manifest.json entry has this method and route"})
		}
		if u.Reason == "" {
			problems = append(problems, Problem{Subject: subject, Detail: "listed in testdata/label_unrecorded.txt without a reason"})
		}
	}
	sortProblems(problems)
	return results, problems
}

// ParseManifestEntries reads the endpoints of coverage_manifest.json as Entry values, in file order.
func ParseManifestEntries(manifest []byte) ([]Entry, error) {
	var m struct {
		Endpoints []struct {
			Method          string   `json:"method"`
			Route           string   `json:"route"`
			Symbols         []string `json:"symbols"`
			API             string   `json:"api"`
			APIExperimental bool     `json:"api_experimental"`
		} `json:"endpoints"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		return nil, fmt.Errorf("published: coverage_manifest.json: %w", err)
	}
	out := make([]Entry, 0, len(m.Endpoints))
	for _, e := range m.Endpoints {
		out = append(out, Entry{Method: e.Method, Route: e.Route, Symbols: e.Symbols, API: Label(e.API), APIExperimental: e.APIExperimental})
	}
	return out, nil
}

// ApplyLabels returns manifest with each result's entry (matched by method and route) given "api": "<label>" and, when
// APIExperimental is true, "api_experimental": true, and with "api_experimental" removed where it is false. The api
// member follows the entry's "coverage" member, and api_experimental follows api; every other byte of manifest is kept.
// It fails when a result names no entry. It is what the label test's update flag writes.
func ApplyLabels(manifest []byte, results []LabelResult) ([]byte, error) {
	objs, err := endpointObjects(manifest)
	if err != nil {
		return nil, err
	}
	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	for _, r := range results {
		found := false
		for _, o := range objs {
			if o.method != r.Method || o.route != r.Route {
				continue
			}
			found = true
			cov := -1
			for i, m := range o.members {
				if m.key == "coverage" {
					cov = i
				}
			}
			if cov < 0 {
				return nil, fmt.Errorf("published: entry %s %s has no coverage member", r.Method, r.Route)
			}
			// The separator before coverage (a comma, a newline and the entry's indent) is reused for the members
			// written after it.
			sep := ", "
			if cov > 0 {
				sep = string(manifest[o.members[cov-1].valEnd:o.members[cov].keyStart])
			}
			// Members at the head of the object go in one cut up to the first member that stays.
			head := 0
			for head < len(o.members) && (o.members[head].key == "api" || o.members[head].key == "api_experimental") {
				head++
			}
			if head == len(o.members) {
				return nil, fmt.Errorf("published: entry %s %s has no member but the labels", r.Method, r.Route)
			}
			if head > 0 {
				edits = append(edits, edit{o.members[0].keyStart, o.members[head].keyStart, ""})
			}
			for i, m := range o.members {
				if i < head || (m.key != "api" && m.key != "api_experimental") {
					continue
				}
				edits = append(edits, edit{o.members[i-1].valEnd, m.valEnd, ""})
			}
			text := sep + `"api": ` + quote(string(r.Label))
			if r.APIExperimental {
				text += sep + `"api_experimental": true`
			}
			at := o.members[cov].valEnd
			edits = append(edits, edit{at, at, text})
		}
		if !found {
			return nil, fmt.Errorf("published: no coverage_manifest.json entry is %s %s", r.Method, r.Route)
		}
	}
	// Apply from the end of the file. At one offset the longer span (a deletion of an api member right after coverage)
	// goes first, so the insertion there lands before what is left.
	sort.SliceStable(edits, func(a, b int) bool {
		if edits[a].start != edits[b].start {
			return edits[a].start > edits[b].start
		}
		return edits[a].end > edits[b].end
	})
	out := append([]byte(nil), manifest...)
	for _, e := range edits {
		tail := append([]byte(e.text), out[e.end:]...)
		out = append(out[:e.start], tail...)
	}
	return out, nil
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// manifestMember is one member of an endpoint object, with byte offsets into the manifest.
type manifestMember struct {
	key              string
	keyStart, valEnd int
}

type manifestObject struct {
	method, route string
	members       []manifestMember
}

// endpointObjects scans the manifest's top-level "endpoints" array and returns each object's members with offsets.
func endpointObjects(data []byte) ([]manifestObject, error) {
	if !json.Valid(data) {
		return nil, errors.New("published: coverage_manifest.json is not valid JSON")
	}
	s := &scanner{data: data}
	s.ws()
	if !s.eat('{') {
		return nil, s.fail("want an object")
	}
	var out []manifestObject
	seen := false
	for {
		s.ws()
		if s.eat('}') || s.i >= len(s.data) {
			break
		}
		key, err := s.str()
		if err != nil {
			return nil, err
		}
		s.ws()
		if !s.eat(':') {
			return nil, s.fail("want ':'")
		}
		s.ws()
		if key != "endpoints" {
			if err := s.value(); err != nil {
				return nil, err
			}
		} else {
			seen = true
			if !s.eat('[') {
				return nil, s.fail("endpoints is not an array")
			}
			for {
				s.ws()
				if s.eat(']') {
					break
				}
				o, err := s.object()
				if err != nil {
					return nil, err
				}
				out = append(out, o)
				s.ws()
				s.eat(',')
			}
		}
		s.ws()
		s.eat(',')
	}
	if !seen {
		return nil, errors.New("published: coverage_manifest.json has no endpoints array")
	}
	return out, nil
}

// scanner walks a JSON document that json.Valid accepted, recording offsets.
type scanner struct {
	data []byte
	i    int
}

func (s *scanner) fail(what string) error {
	return fmt.Errorf("published: coverage_manifest.json at byte %d: %s", s.i, what)
}

func (s *scanner) ws() {
	for s.i < len(s.data) && strings.IndexByte(" \t\r\n", s.data[s.i]) >= 0 {
		s.i++
	}
}

func (s *scanner) eat(c byte) bool {
	if s.i < len(s.data) && s.data[s.i] == c {
		s.i++
		return true
	}
	return false
}

// str reads a JSON string and returns its decoded value.
func (s *scanner) str() (string, error) {
	start := s.i
	if !s.eat('"') {
		return "", s.fail("want a string")
	}
	for s.i < len(s.data) {
		switch s.data[s.i] {
		case '\\':
			s.i += 2
			continue
		case '"':
			s.i++
			var v string
			if err := json.Unmarshal(s.data[start:s.i], &v); err != nil {
				return "", s.fail(err.Error())
			}
			return v, nil
		}
		s.i++
	}
	return "", s.fail("an unterminated string")
}

// value skips one JSON value.
func (s *scanner) value() error {
	if s.i >= len(s.data) {
		return s.fail("want a value")
	}
	switch s.data[s.i] {
	case '"':
		_, err := s.str()
		return err
	case '{', '[':
		depth := 0
		for s.i < len(s.data) {
			switch s.data[s.i] {
			case '"':
				if _, err := s.str(); err != nil {
					return err
				}
				continue
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 0 {
					s.i++
					return nil
				}
			}
			s.i++
		}
		return s.fail("an unterminated value")
	default:
		for s.i < len(s.data) && strings.IndexByte(",}] \t\r\n", s.data[s.i]) < 0 {
			s.i++
		}
		return nil
	}
}

func (s *scanner) object() (manifestObject, error) {
	var o manifestObject
	if !s.eat('{') {
		return o, s.fail("an endpoint is not an object")
	}
	for {
		s.ws()
		if s.eat('}') {
			return o, nil
		}
		keyStart := s.i
		key, err := s.str()
		if err != nil {
			return o, err
		}
		s.ws()
		if !s.eat(':') {
			return o, s.fail("want ':'")
		}
		s.ws()
		valStart := s.i
		if err := s.value(); err != nil {
			return o, err
		}
		if key == "method" || key == "route" {
			var v string
			if err := json.Unmarshal(s.data[valStart:s.i], &v); err != nil {
				return o, s.fail(key + " is not a string")
			}
			if key == "method" {
				o.method = v
			} else {
				o.route = v
			}
		}
		o.members = append(o.members, manifestMember{key: key, keyStart: keyStart, valEnd: s.i})
		s.ws()
		s.eat(',')
	}
}
