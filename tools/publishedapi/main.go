// Command publishedapi generates testdata/published_api.txt and testdata/published_properties.txt from the OpenAPI files
// Forward publishes (api/apis/*.yaml) at one pinned commit of its source, or, with -check, fails when the committed files
// differ from what that commit gives.
//
// It lives in its own module so that its YAML parser is never a requirement of the SDK's module or of a consumer's. Run
// it from the repository root as
//
//	go -C tools/publishedapi run . -fwd ~/src/fwd -pins "$PWD/scripts/forward-pins" -out "$PWD/testdata"          # write
//	go -C tools/publishedapi run . -fwd ~/src/fwd -pins "$PWD/scripts/forward-pins" -out "$PWD/testdata" -check   # compare
//
// Flags:
//
//	-fwd <dir>     Forward's source: a git directory (a work tree or a bare repository). Required.
//	-pins <file>   a pins file of name=commit lines ("#" starts a comment), as scripts/forward-pins. Required.
//	-pin <name>    which pin to read; default stable.
//	-out <dir>     the directory that holds (or receives) published_api.txt and published_properties.txt. Required.
//	-check         compare with the files in -out instead of writing them.
//
// It resolves the pin with git rev-parse, reads every file under api/ at that commit with git archive (api/apis/*.yaml
// are the published files; a $ref may reach any file under api/, and a reference that cannot be resolved, within a file
// or to another one, fails the run), and renders both files with the line formats of the SDK's
// internal/domain/published package, each with the header naming the resolved commit.
//
// Output: progress and results go to stdout, failures to stderr, each line prefixed "publishedapi: ".
//
//	publishedapi: stable 6bc6d4fbb0690bbbaa7ce17e2216885974df7e0f: 30 files, 223 operations, 1234 properties
//	publishedapi: wrote <out>/published_api.txt
//	publishedapi: wrote <out>/published_properties.txt
//
// In check mode the last two lines are "<file>: up to date" for an exact file. For a file that differs, or is missing,
// it writes to stderr one line per difference, "<file>: missing line: <line>" (in the generated content, not in the
// file) or "<file>: extra line: <line>" (in the file, not in the generated content), each as Go would quote the line,
// then "publishedapi: <file> differs from <pin> <commit>; run without -check to regenerate". It never writes in check
// mode.
//
// Exit status: 0 when the files were written, or match in check mode; 1 when check mode found a difference (including a
// missing file); 2 for a usage error (a missing or unknown flag, a pin name not in the pins file); 3 when the files
// could not be generated (git failed, the commit does not exist, a YAML file does not parse, a $ref cannot be resolved,
// an operation has no or a repeated operationId, or a value the line format cannot carry). On exit status 3 nothing is
// written.
//
// What it reads from each operation: the path key's path (a "#fragment" is dropped) and its "?query" pairs (the key);
// the query parameters declared on the path item and the operation (the operation's win by name), each through $ref,
// with its allowed values from enum and const, directly or through oneOf/anyOf (an alternative without listed values
// leaves the parameter unrestricted), and for an array parameter from its items; the Experimental tag; and the property
// names of the request body and of every 2xx response (every media type's schema, and its itemSchema for a sequential
// media type), nested ones as dotted paths, arrays adding no segment, every $ref followed and allOf/oneOf/anyOf merged.
// additionalProperties names no property and adds nothing. A schema already being walked on the current path (a
// recursive schema) is not walked again.
package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/forwardnetworks/forward-go-sdk/v26/internal/domain/published"
)

// Exit statuses.
const (
	exitOK         = 0
	exitDiffers    = 1
	exitUsage      = 2
	exitGeneration = 3
)

const (
	apiFile   = "published_api.txt"
	propsFile = "published_properties.txt"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// options are the parsed flags.
type options struct {
	fwd, pins, pin, out string
	check               bool
}

// run is the whole command, so that it can be called in-process: it parses args and returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("publishedapi", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o options
	fs.StringVar(&o.fwd, "fwd", "", "Forward source git directory (required)")
	fs.StringVar(&o.pins, "pins", "", "pins file of name=commit lines (required)")
	fs.StringVar(&o.pin, "pin", "stable", "the pin to read")
	fs.StringVar(&o.out, "out", "", "directory of published_api.txt and published_properties.txt (required)")
	fs.BoolVar(&o.check, "check", false, "compare with the files in -out instead of writing them")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	usage := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "publishedapi: "+format+"\n", a...)
		return exitUsage
	}
	switch {
	case fs.NArg() != 0:
		return usage("unexpected arguments %q", fs.Args())
	case o.fwd == "":
		return usage("-fwd is required")
	case o.pins == "":
		return usage("-pins is required")
	case o.out == "":
		return usage("-out is required")
	}
	pinsData, err := os.ReadFile(o.pins)
	if err != nil {
		return usage("read the pins file: %v", err)
	}
	pinned, err := readPin(pinsData, o.pin)
	if err != nil {
		return usage("%s: %v", o.pins, err)
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "publishedapi: %v\n", err)
		return exitGeneration
	}
	commit, err := git(o.fwd, "rev-parse", "--verify", "--end-of-options", pinned+"^{commit}")
	if err != nil {
		return fail(fmt.Errorf("resolve %s=%s in %s: %w", o.pin, pinned, o.fwd, err))
	}
	commit = strings.TrimSpace(commit)
	files, err := readAPI(o.fwd, commit)
	if err != nil {
		return fail(err)
	}
	ops, props, err := generate(files)
	if err != nil {
		return fail(err)
	}
	apiData, err := published.FormatOperations(commit, ops)
	if err != nil {
		return fail(err)
	}
	propsData, err := published.FormatProperties(commit, props)
	if err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "publishedapi: %s %s: %d files, %d operations, %d properties\n", o.pin, commit, len(files), len(ops), len(props))
	outputs := []struct {
		name string
		data []byte
	}{{apiFile, apiData}, {propsFile, propsData}}
	if !o.check {
		// Both files are written beside their targets first and renamed only when both writes succeeded, so a failed
		// write never leaves one file regenerated and the other stale.
		var temps []string
		defer func() {
			for _, t := range temps {
				_ = os.Remove(t)
			}
		}()
		for _, f := range outputs {
			tmp, err := os.CreateTemp(o.out, "."+f.name+".*")
			if err != nil {
				return fail(err)
			}
			temps = append(temps, tmp.Name())
			_, werr := tmp.Write(f.data)
			cerr := tmp.Close()
			if werr != nil {
				return fail(werr)
			}
			if cerr != nil {
				return fail(cerr)
			}
			if err := os.Chmod(tmp.Name(), 0o644); err != nil {
				return fail(err)
			}
		}
		for i, f := range outputs {
			p := filepath.Join(o.out, f.name)
			if err := os.Rename(temps[i], p); err != nil {
				return fail(err)
			}
			fmt.Fprintf(stdout, "publishedapi: wrote %s\n", p)
		}
		return exitOK
	}
	status := exitOK
	for _, f := range outputs {
		have, err := os.ReadFile(filepath.Join(o.out, f.name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fail(err)
		}
		if err == nil && bytes.Equal(have, f.data) {
			fmt.Fprintf(stdout, "publishedapi: %s: up to date\n", f.name)
			continue
		}
		status = exitDiffers
		if err != nil {
			fmt.Fprintf(stderr, "%s: the file is missing\n", f.name)
		}
		for _, d := range diffLines(splitLines(f.data), splitLines(have)) {
			fmt.Fprintf(stderr, "%s: %s\n", f.name, d)
		}
		fmt.Fprintf(stderr, "publishedapi: %s differs from %s %s; run without -check to regenerate\n", f.name, o.pin, commit)
	}
	return status
}

// readPin returns the commit a pins file gives name.
func readPin(data []byte, name string) (string, error) {
	var found []string
	for _, l := range strings.Split(string(data), "\n") {
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = l[:i]
		}
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if ok && strings.TrimSpace(k) == name {
			found = append(found, strings.TrimSpace(v))
		}
	}
	// As published.StablePin: exactly one line, so a duplicate never silently picks the last commit.
	switch {
	case len(found) == 0:
		return "", fmt.Errorf("names no pin %q", name)
	case len(found) > 1:
		return "", fmt.Errorf("has %d %s= lines, want one", len(found), name)
	case found[0] == "":
		return "", fmt.Errorf("the %s= line names no commit", name)
	}
	return found[0], nil
}

func splitLines(data []byte) []string {
	s := strings.TrimSuffix(string(data), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// diffLines lists the lines of want not in have ("missing line") and of have not in want ("extra line"), counting
// repeats; when both sets agree but the order differs it says so.
func diffLines(want, have []string) []string {
	count := map[string]int{}
	for _, l := range have {
		count[l]++
	}
	var out []string
	for _, l := range want {
		if count[l] > 0 {
			count[l]--
			continue
		}
		out = append(out, fmt.Sprintf("missing line: %q", l))
	}
	for _, l := range have {
		if count[l] > 0 {
			count[l]--
			out = append(out, fmt.Sprintf("extra line: %q", l))
		}
	}
	if len(out) == 0 {
		out = append(out, "the lines are out of order")
	}
	return out
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// readAPI reads every regular file under api/ at commit.
func readAPI(dir, commit string) (map[string][]byte, error) {
	cmd := exec.Command("git", "-C", dir, "archive", "--format=tar", commit, "api")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git archive %s api: %v: %s", commit, err, strings.TrimSpace(stderr.String()))
	}
	files := map[string][]byte{}
	tr := tar.NewReader(&stdout)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read the archive of api/: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", h.Name, err)
		}
		files[path.Clean(h.Name)] = data
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("commit %s has no files under api/", commit)
	}
	return files, nil
}

// generate turns the files under api/ at the pinned commit (keyed by their path in Forward's source, such as
// api/apis/aliases.yaml and api/schemas/aliases/Alias.yaml) into the operations of api/apis/*.yaml and their request and
// success-response properties, as the published package's formats define them.
func generate(files map[string][]byte) ([]published.Operation, []published.Property, error) {
	g := &generator{files: files, docs: map[string]*yaml.Node{}}
	var apis []string
	for name := range files {
		if path.Dir(name) == "api/apis" && (strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")) {
			apis = append(apis, name)
		}
	}
	sort.Strings(apis)
	if len(apis) == 0 {
		return nil, nil, errors.New("no api/apis/*.yaml files")
	}
	seen := map[string]string{}
	var ops []published.Operation
	var props []published.Property
	for _, file := range apis {
		root, err := g.doc(file)
		if err != nil {
			return nil, nil, err
		}
		paths := mapGet(root, "paths")
		if paths == nil {
			continue
		}
		if paths.Kind != yaml.MappingNode {
			return nil, nil, fmt.Errorf("%s: paths is not a mapping", file)
		}
		for i := 0; i+1 < len(paths.Content); i += 2 {
			pathKey := paths.Content[i].Value
			itemLoc, err := g.deref(loc{file, paths.Content[i+1]})
			if err != nil {
				return nil, nil, fmt.Errorf("%s: path %s: %w", file, pathKey, err)
			}
			fileOps, fileProps, err := g.pathItem(file, pathKey, itemLoc, seen)
			if err != nil {
				return nil, nil, err
			}
			ops = append(ops, fileOps...)
			props = append(props, fileProps...)
		}
	}
	sort.Slice(ops, func(a, b int) bool { return ops[a].ID < ops[b].ID })
	return ops, props, nil
}

var methods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace", "query"}

func (g *generator) pathItem(file, pathKey string, item loc, seen map[string]string) ([]published.Operation, []published.Property, error) {
	p, _, _ := strings.Cut(pathKey, "#")
	p, query, _ := strings.Cut(p, "?")
	var key []published.KeyPair
	if query != "" {
		for _, pair := range strings.Split(query, "&") {
			n, v, has := strings.Cut(pair, "=")
			dn, err1 := url.QueryUnescape(n)
			dv, err2 := url.QueryUnescape(v)
			if err1 != nil || err2 != nil || dn == "" {
				return nil, nil, fmt.Errorf("%s: path %s: the query %q does not decode", file, pathKey, query)
			}
			key = append(key, published.KeyPair{Name: dn, Value: dv, HasValue: has})
		}
	}
	if item.node.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("%s: path %s is not a mapping", file, pathKey)
	}
	shared, err := g.queryParams(item, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: path %s: %w", file, pathKey, err)
	}
	var ops []published.Operation
	var props []published.Property
	for _, m := range methods {
		opNode := mapGet(item.node, m)
		if opNode == nil {
			continue
		}
		opLoc, err := g.deref(loc{item.file, opNode})
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %s %s: %w", file, m, pathKey, err)
		}
		where := fmt.Sprintf("%s: %s %s", file, strings.ToUpper(m), pathKey)
		idNode := mapGet(opLoc.node, "operationId")
		if idNode == nil || idNode.Kind != yaml.ScalarNode || idNode.Value == "" {
			return nil, nil, fmt.Errorf("%s has no operationId", where)
		}
		id := idNode.Value
		if prev, dup := seen[id]; dup {
			return nil, nil, fmt.Errorf("%s repeats operationId %q (first in %s)", where, id, prev)
		}
		seen[id] = where
		params, err := g.queryParams(opLoc, shared)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", where, err)
		}
		op := published.Operation{ID: id, Method: strings.ToUpper(m), Path: p, Key: key, Params: params}
		if tags := mapGet(opLoc.node, "tags"); tags != nil && tags.Kind == yaml.SequenceNode {
			for _, t := range tags.Content {
				if t.Kind == yaml.ScalarNode && t.Value == "Experimental" {
					op.Experimental = true
				}
			}
		}
		ops = append(ops, op)
		for _, side := range []string{"request", "response"} {
			names := map[string]bool{}
			var err error
			if side == "request" {
				err = g.requestProps(opLoc, names)
			} else {
				err = g.responseProps(opLoc, names)
			}
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %s: %w", where, side, err)
			}
			for n := range names {
				props = append(props, published.Property{OperationID: id, Side: side, Path: n})
			}
		}
	}
	return ops, props, nil
}

// queryParams reads the parameters of a path item or operation; base (the path item's) is overridden by name.
func (g *generator) queryParams(at loc, base []published.Param) ([]published.Param, error) {
	byName := map[string]published.Param{}
	for _, p := range base {
		byName[p.Name] = p
	}
	list := mapGet(at.node, "parameters")
	if list != nil {
		if list.Kind != yaml.SequenceNode {
			return nil, errors.New("parameters is not a list")
		}
		for _, raw := range list.Content {
			pl, err := g.deref(loc{at.file, raw})
			if err != nil {
				return nil, err
			}
			name, in := scalar(pl.node, "name"), scalar(pl.node, "in")
			if name == "" {
				return nil, errors.New("a parameter has no name")
			}
			if in != "query" {
				continue
			}
			param := published.Param{Name: name}
			if s := mapGet(pl.node, "schema"); s != nil {
				sl, err := g.deref(loc{pl.file, s})
				if err != nil {
					return nil, fmt.Errorf("parameter %s: %w", name, err)
				}
				if isArray(sl.node) {
					param.Array = true
					if items := mapGet(sl.node, "items"); items != nil {
						sl = loc{sl.file, items}
					} else {
						sl = loc{}
					}
				}
				if sl.node != nil {
					values, restricted, err := g.values(sl, 0)
					if err != nil {
						return nil, fmt.Errorf("parameter %s: %w", name, err)
					}
					if restricted {
						param.Values = values
					}
				}
			}
			byName[name] = param
		}
	}
	out := make([]published.Param, 0, len(byName))
	for _, p := range byName {
		out = append(out, p)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// values returns a parameter schema's allowed values; restricted is false when it lists none.
func (g *generator) values(at loc, depth int) ([]string, bool, error) {
	if depth > 64 {
		return nil, false, errors.New("the schema's references do not end")
	}
	at, err := g.deref(at)
	if err != nil {
		return nil, false, err
	}
	set := map[string]bool{}
	restricted := false
	if enum := mapGet(at.node, "enum"); enum != nil {
		if enum.Kind != yaml.SequenceNode {
			return nil, false, errors.New("enum is not a list")
		}
		restricted = true
		for _, v := range enum.Content {
			s, ok, err := scalarValue(v)
			if err != nil {
				return nil, false, err
			}
			if ok {
				set[s] = true
			}
		}
	}
	if c := mapGet(at.node, "const"); c != nil {
		s, ok, err := scalarValue(c)
		if err != nil {
			return nil, false, err
		}
		restricted = true
		if ok {
			set[s] = true
		}
	}
	for _, kw := range []string{"oneOf", "anyOf"} {
		alts := mapGet(at.node, kw)
		if alts == nil {
			continue
		}
		if alts.Kind != yaml.SequenceNode {
			return nil, false, fmt.Errorf("%s is not a list", kw)
		}
		all := true
		for _, a := range alts.Content {
			vs, r, err := g.values(loc{at.file, a}, depth+1)
			if err != nil {
				return nil, false, err
			}
			if !r {
				all = false
			}
			for _, v := range vs {
				set[v] = true
			}
		}
		if !all {
			return nil, false, nil
		}
		restricted = true
	}
	if !restricted {
		return nil, false, nil
	}
	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Strings(out)
	return out, true, nil
}

// scalarValue renders an enum or const value as it is sent: a string as itself, any other scalar as its JSON text. A
// null is not a value that can be sent (ok false).
func scalarValue(n *yaml.Node) (string, bool, error) {
	if n.Kind != yaml.ScalarNode {
		return "", false, fmt.Errorf("line %d: an allowed value is not a scalar", n.Line)
	}
	if n.Tag == "!!null" {
		return "", false, nil
	}
	return n.Value, true, nil
}

func (g *generator) requestProps(op loc, names map[string]bool) error {
	body := mapGet(op.node, "requestBody")
	if body == nil {
		return nil
	}
	bl, err := g.deref(loc{op.file, body})
	if err != nil {
		return err
	}
	return g.contentProps(bl, names)
}

func (g *generator) responseProps(op loc, names map[string]bool) error {
	responses := mapGet(op.node, "responses")
	if responses == nil {
		return nil
	}
	if responses.Kind != yaml.MappingNode {
		return errors.New("responses is not a mapping")
	}
	for i := 0; i+1 < len(responses.Content); i += 2 {
		if !strings.HasPrefix(responses.Content[i].Value, "2") {
			continue
		}
		rl, err := g.deref(loc{op.file, responses.Content[i+1]})
		if err != nil {
			return fmt.Errorf("response %s: %w", responses.Content[i].Value, err)
		}
		if err := g.contentProps(rl, names); err != nil {
			return fmt.Errorf("response %s: %w", responses.Content[i].Value, err)
		}
	}
	return nil
}

// contentProps walks every media type's schema and itemSchema of a request body or response.
func (g *generator) contentProps(at loc, names map[string]bool) error {
	content := mapGet(at.node, "content")
	if content == nil || content.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(content.Content); i += 2 {
		ml, err := g.deref(loc{at.file, content.Content[i+1]})
		if err != nil {
			return err
		}
		for _, kw := range []string{"schema", "itemSchema"} {
			if s := mapGet(ml.node, kw); s != nil {
				if err := g.walk(loc{ml.file, s}, "", names, nil); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// walk adds the dotted property names of a schema under prefix. stack holds the schemas being walked on this path, so a
// recursive schema stops.
func (g *generator) walk(at loc, prefix string, names map[string]bool, stack []*yaml.Node) error {
	at, err := g.deref(at)
	if err != nil {
		return err
	}
	if at.node.Kind != yaml.MappingNode {
		return nil
	}
	for _, s := range stack {
		if s == at.node {
			return nil
		}
	}
	stack = append(stack, at.node)
	for _, kw := range []string{"allOf", "oneOf", "anyOf"} {
		if alts := mapGet(at.node, kw); alts != nil {
			if alts.Kind != yaml.SequenceNode {
				return fmt.Errorf("line %d: %s is not a list", alts.Line, kw)
			}
			for _, a := range alts.Content {
				if err := g.walk(loc{at.file, a}, prefix, names, stack); err != nil {
					return err
				}
			}
		}
	}
	if items := mapGet(at.node, "items"); items != nil {
		if err := g.walk(loc{at.file, items}, prefix, names, stack); err != nil {
			return err
		}
	}
	if props := mapGet(at.node, "properties"); props != nil {
		if props.Kind != yaml.MappingNode {
			return fmt.Errorf("line %d: properties is not a mapping", props.Line)
		}
		for i := 0; i+1 < len(props.Content); i += 2 {
			p := props.Content[i].Value
			if prefix != "" {
				p = prefix + "." + props.Content[i].Value
			}
			names[p] = true
			if err := g.walk(loc{at.file, props.Content[i+1]}, p, names, stack); err != nil {
				return err
			}
		}
	}
	return nil
}

// generator holds the files and their parsed documents.
type generator struct {
	files map[string][]byte
	docs  map[string]*yaml.Node
}

// loc is a node and the file it is in, which a relative $ref resolves against.
type loc struct {
	file string
	node *yaml.Node
}

// doc returns a file's parsed root node.
func (g *generator) doc(file string) (*yaml.Node, error) {
	if d, ok := g.docs[file]; ok {
		return d, nil
	}
	data, ok := g.files[file]
	if !ok {
		return nil, fmt.Errorf("no file %s", file)
	}
	d, err := parseYAML(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	g.docs[file] = d
	return d, nil
}

// deref follows $ref until the node is not a reference.
func (g *generator) deref(at loc) (loc, error) {
	for i := 0; ; i++ {
		if at.node == nil {
			return at, errors.New("a missing node")
		}
		if at.node.Kind == yaml.AliasNode {
			at.node = at.node.Alias
			continue
		}
		ref := mapGet(at.node, "$ref")
		if ref == nil {
			return at, nil
		}
		if i > 64 {
			return at, fmt.Errorf("%s: the references from line %d do not end", at.file, at.node.Line)
		}
		next, err := g.resolve(at.file, ref)
		if err != nil {
			return at, err
		}
		at = next
	}
}

// resolve finds the target of a $ref written in file.
func (g *generator) resolve(file string, ref *yaml.Node) (loc, error) {
	if ref.Kind != yaml.ScalarNode {
		return loc{}, fmt.Errorf("%s line %d: $ref is not a string", file, ref.Line)
	}
	target, fragment, _ := strings.Cut(ref.Value, "#")
	tfile := file
	if target != "" {
		if strings.Contains(target, "://") || strings.HasPrefix(target, "/") {
			return loc{}, fmt.Errorf("%s line %d: $ref %q is not relative", file, ref.Line, ref.Value)
		}
		tfile = path.Join(path.Dir(file), target)
	}
	if _, ok := g.files[tfile]; !ok {
		return loc{}, fmt.Errorf("%s line %d: $ref %q: no file %s", file, ref.Line, ref.Value, tfile)
	}
	n, err := g.doc(tfile)
	if err != nil {
		return loc{}, err
	}
	if fragment != "" {
		if !strings.HasPrefix(fragment, "/") {
			return loc{}, fmt.Errorf("%s line %d: $ref %q: the fragment is not a JSON pointer", file, ref.Line, ref.Value)
		}
		for _, tok := range strings.Split(fragment[1:], "/") {
			tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
			if dec, err := url.PathUnescape(tok); err == nil {
				tok = dec
			}
			var next *yaml.Node
			switch n.Kind {
			case yaml.MappingNode:
				next = mapGet(n, tok)
			case yaml.SequenceNode:
				var i int
				if _, err := fmt.Sscanf(tok, "%d", &i); err == nil && i >= 0 && i < len(n.Content) {
					next = n.Content[i]
				}
			}
			if next == nil {
				return loc{}, fmt.Errorf("%s line %d: $ref %q: %s has no %q", file, ref.Line, ref.Value, tfile, tok)
			}
			n = next
		}
	}
	return loc{tfile, n}, nil
}

// parseYAML decodes one file into a node tree, keeping the key order the generator's sorting does not depend on but its
// error messages cite.
func parseYAML(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, errors.New("not a single YAML document")
	}
	return doc.Content[0], nil
}

func mapGet(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func scalar(n *yaml.Node, key string) string {
	if v := mapGet(n, key); v != nil && v.Kind == yaml.ScalarNode {
		return v.Value
	}
	return ""
}

// isArray reports whether a schema's type is array (alone or with null).
func isArray(n *yaml.Node) bool {
	t := mapGet(n, "type")
	if t == nil {
		return mapGet(n, "items") != nil
	}
	if t.Kind == yaml.ScalarNode {
		return t.Value == "array"
	}
	for _, c := range t.Content {
		if c.Value == "array" {
			return true
		}
	}
	return false
}
