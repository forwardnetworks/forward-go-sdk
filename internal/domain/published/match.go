package published

import (
	"errors"
	"sort"
	"strings"
)

// Request is one request the SDK sent, as a recording server saw it: the method, the escaped path (r.URL.EscapedPath(),
// /api prefix included) and the raw query (r.URL.RawQuery, without "?"). A wire-golden line `mode="..." METHOD /api/x?y=z ...`
// gives Method "METHOD", Path "/api/x" and RawQuery "y=z".
type Request struct {
	Method   string
	Path     string
	RawQuery string
}

// Placeholder is the value the coverage tests' argument synthesizer puts in every string. A request that carries it, in
// any letter case, for a parameter that is part of an operation's key or has listed allowed values on that method and
// path, may fail to match only because of it (see PlaceholderOnly).
const Placeholder = "v1"

// Match returns the operations of ops that req is, sorted by ID; nil when it is none. The result does not depend on the
// order of ops or of req's query parameters.
//
// Paths are compared after the /api prefix is removed from req.Path (a path without it matches nothing), split at "/"
// into segments, each segment then percent-decoded (so an encoded slash stays inside its segment; a segment that does
// not decode matches nothing), segment by segment against the operation's path: the same number of segments; a literal
// segment equal after decoding; a segment that is wholly a parameter ({id}) matches any one non-empty segment; a segment
// with a literal prefix and a parameter (CLI-{profileId}) matches a segment that starts with the prefix and has at least
// one more character. The raw query is split at "&" into name=value pairs (a pair without "=" has an empty value), each
// name and value percent-decoded, "+" read as a space.
//
// req matches an operation when all of these hold: the method is equal; the path matches; every key pair of the
// operation is in the request with that value (a pair without a value requires only the name); the request carries an
// action parameter only if the key has one; every query name in the request is declared by the operation or is in its
// key; and for each declared parameter with allowed values, every value the request sends for it (each repetition, and
// for an array parameter each part after splitting at commas) is one of them.
//
// Among the operations that match, those with the most key pairs win; among those, the ones with the most wholly or
// partly literal path segments; every operation still tied is returned.
func Match(ops []Operation, req Request) []Operation {
	return match(ops, req, nil)
}

// queryPair is one decoded name=value pair of a request's query.
type queryPair struct{ name, value string }

// requestParts decodes req's path segments and query pairs; ok is false when either does not decode or the path has no
// /api prefix.
func requestParts(req Request) (segs []string, pairs []queryPair, ok bool) {
	segs, ok = pathSegments(req.Path)
	if !ok {
		return nil, nil, false
	}
	if req.RawQuery != "" {
		for _, p := range strings.Split(req.RawQuery, "&") {
			n, v, _ := strings.Cut(p, "=")
			dn, err1 := unescape(n, true)
			dv, err2 := unescape(v, true)
			if err1 != nil || err2 != nil {
				return nil, nil, false
			}
			pairs = append(pairs, queryPair{dn, dv})
		}
	}
	return segs, pairs, true
}

// pathSegments splits an /api path into its decoded segments, the first being the empty one before the leading slash.
func pathSegments(path string) ([]string, bool) {
	rest, ok := strings.CutPrefix(path, "/api/")
	if !ok {
		return nil, false
	}
	return decodedSegments("/" + rest)
}

// decodedSegments splits an absolute path on "/" and decodes each segment; the first segment is the empty one before
// the leading slash.
func decodedSegments(path string) ([]string, bool) {
	if !strings.HasPrefix(path, "/") {
		return nil, false
	}
	raw := strings.Split(path, "/")
	segs := make([]string, len(raw))
	for i, s := range raw {
		d, err := unescape(s, false)
		if err != nil {
			return nil, false
		}
		segs[i] = d
	}
	return segs, true
}

// pathMatches compares decoded request segments with an operation path; literal counts its wholly or partly literal
// segments.
func pathMatches(opPath string, segs []string) (literal int, ok bool) {
	osegs := strings.Split(opPath, "/")
	if len(osegs) != len(segs) {
		return 0, false
	}
	for i, o := range osegs {
		s := segs[i]
		open := strings.Index(o, "{")
		switch {
		case open < 0:
			literal++
			if o != s {
				return 0, false
			}
		case open == 0 && strings.HasSuffix(o, "}"):
			if s == "" {
				return 0, false
			}
		default:
			literal++
			if len(s) <= open || !strings.HasPrefix(s, o[:open]) {
				return 0, false
			}
		}
	}
	return literal, true
}

// match is Match, disregarding the values of the query names in loose (PlaceholderOnly's rule).
func match(ops []Operation, req Request, loose map[string]bool) []Operation {
	segs, pairs, ok := requestParts(req)
	if !ok {
		return nil
	}
	type cand struct {
		op            Operation
		keys, literal int
	}
	var cands []cand
	for _, op := range ops {
		if op.Method != req.Method {
			continue
		}
		literal, ok := pathMatches(op.Path, segs)
		if !ok || !queryMatches(op, pairs, loose) {
			continue
		}
		cands = append(cands, cand{op, len(op.Key), literal})
	}
	bestK, bestL := -1, -1
	for _, c := range cands {
		if c.keys > bestK || (c.keys == bestK && c.literal > bestL) {
			bestK, bestL = c.keys, c.literal
		}
	}
	var out []Operation
	for _, c := range cands {
		if c.keys == bestK && c.literal == bestL {
			out = append(out, c.op)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// queryMatches applies Match's query conditions; a name in loose has its key value and allowed values disregarded.
func queryMatches(op Operation, pairs []queryPair, loose map[string]bool) bool {
	keyNames := map[string]bool{}
	for _, k := range op.Key {
		keyNames[k.Name] = true
		found := false
		for _, p := range pairs {
			if p.name == k.Name && (!k.HasValue || loose[k.Name] || p.value == k.Value) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	declared := map[string]Param{}
	for _, p := range op.Params {
		declared[p.Name] = p
	}
	for _, p := range pairs {
		if p.name == "action" && !keyNames["action"] {
			return false
		}
		d, isDeclared := declared[p.name]
		if !isDeclared && !keyNames[p.name] {
			return false
		}
		if !isDeclared || d.Values == nil || loose[p.name] {
			continue
		}
		parts := []string{p.value}
		if d.Array {
			parts = strings.Split(p.value, ",")
		}
		for _, part := range parts {
			if !contains(d.Values, part) {
				return false
			}
		}
	}
	return true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// OnRoute reports whether req falls on a coverage manifest entry's method and route (route as in
// coverage_manifest.json, /api prefix included, {name} segments): the method is equal and the path has the route's
// segments, compared as Match compares paths, a {name} segment matching any one non-empty segment. The query is ignored.
// A route outside /api (the browser sign-in routes) is compared the same way: its requests are recorded and fall on it,
// and since they match no published operation they make it preview.
func OnRoute(method, route string, req Request) bool {
	if method != req.Method || !strings.HasPrefix(route, "/") {
		return false
	}
	segs, ok := decodedSegments(req.Path)
	if !ok {
		return false
	}
	_, ok = pathMatches(route, segs)
	return ok
}

// PlaceholderOnly reports whether req fails to match any operation of ops solely because of the placeholder: Match
// returns nothing for req, and it would return something if the values were disregarded of every query parameter of req
// that has a value equal to Placeholder in any letter case and that, on req's method and path, is part of some
// operation's key or has listed allowed values. Disregarding a parameter's values means its key pair is satisfied by the
// name alone and its allowed values are not checked; every other condition of Match still applies, so a request with an
// undeclared parameter, or an unlisted value other than the placeholder, is not PlaceholderOnly.
func PlaceholderOnly(ops []Operation, req Request) bool {
	if len(Match(ops, req)) != 0 {
		return false
	}
	loose := placeholderNames(ops, req)
	if len(loose) == 0 {
		return false
	}
	return len(match(ops, req, loose)) != 0
}

// placeholderNames returns the query names of req that carry the placeholder (any case) and that, on req's method and
// path, are part of some operation's key or have listed allowed values.
func placeholderNames(ops []Operation, req Request) map[string]bool {
	segs, pairs, ok := requestParts(req)
	if !ok {
		return nil
	}
	restricted := map[string]bool{}
	for _, op := range ops {
		if op.Method != req.Method {
			continue
		}
		if _, ok := pathMatches(op.Path, segs); !ok {
			continue
		}
		for _, k := range op.Key {
			restricted[k.Name] = true
		}
		for _, p := range op.Params {
			if p.Values != nil {
				restricted[p.Name] = true
			}
		}
	}
	var out map[string]bool
	for _, p := range pairs {
		if restricted[p.name] && strings.EqualFold(p.value, Placeholder) {
			if out == nil {
				out = map[string]bool{}
			}
			out[p.name] = true
		}
	}
	return out
}

var errBadEscape = errors.New("published: invalid percent escape")

// unescape percent-decodes s as net/url's PathUnescape (query false) or QueryUnescape (query true, "+" read as a space)
// does, failing on a "%" not followed by two hex digits.
func unescape(s string, query bool) (string, error) {
	if !strings.ContainsAny(s, "%+") {
		return s, nil
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '%':
			if i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2]) {
				return "", errBadEscape
			}
			b.WriteByte(unhex(s[i+1])<<4 | unhex(s[i+2]))
			i += 2
		case c == '+' && query:
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case '0' <= c && c <= '9':
		return c - '0'
	case 'a' <= c && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}
