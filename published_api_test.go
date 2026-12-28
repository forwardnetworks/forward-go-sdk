package forward

// Every operation of Forward's published 26.11 API is sent by a method that claims it
// (or excluded with a reason), and every manifest entry carries the api label its recorded requests imply. The rules are
// in internal/domain/published; these tests feed them the committed files and the requests the SDK really sends.

import (
	"bytes"
	"compress/gzip"
	"context"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/internal/domain/published"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

var updateAPILabels = flag.Bool("update-api-labels", false, "write the computed api labels into coverage_manifest.json")

// pubAPIArgCall is one argument-table entry: a call through symbol that the synthesized arguments cannot make (a
// value-restricted or key parameter the placeholder "v1" fails, a kind the synthesizer does not pick, or an argument
// check the synthesized value fails). op is the published operation the call sends, or empty when it sends none on
// purpose (a preview route, or a request that must stay preview); TestPublishedAPIArgTableSendsItsOperations checks it.
type pubAPIArgCall struct {
	op, symbol string
	call       func(ctx context.Context, c *Client)
}

func pubAPIStr(s string) *string { return &s }

// pubAPIGzip is a valid gzip stream, which CVEIndex.Put checks before it sends.
func pubAPIGzip() []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write([]byte("{}"))
	_ = w.Close()
	return b.Bytes()
}

// pubAPIArgTable is the argument table, keyed by operation id and method.
func pubAPIArgTable() []pubAPIArgCall {
	internet, intranet, l2vpn := ports.SyntheticInternet, ports.SyntheticIntranet, ports.SyntheticL2VPN
	conn := ports.SyntheticConnection{UplinkPort: ports.SyntheticDevicePort{Device: "d1", Port: "p1"}}
	filter := ports.SyntheticConnectionFilter{UplinkDevice: "d1", UplinkPort: "p1", GatewayDevice: "d2", GatewayPort: "p2", VLAN: "10"}
	endpoints := func(kind string) []ports.Endpoint { return []ports.Endpoint{{Type: kind, Name: "e1", Host: "h1"}} }
	table := []pubAPIArgCall{
		{"addInternetNodeConnection", "SyntheticNodes.AddConnection", func(ctx context.Context, c *Client) {
			_, _ = c.SyntheticNodes.AddConnection(ctx, "", internet, "", conn)
		}},
		{"addIntranetNodeConnection", "SyntheticNodes.AddConnection", func(ctx context.Context, c *Client) {
			_, _ = c.SyntheticNodes.AddConnection(ctx, "", intranet, "n1", conn)
		}},
		{"getInternetNodeConnections", "SyntheticNodes.Connections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.Connections(ctx, "", internet, "", ports.SyntheticConnectionFilter{})
			_, _, _ = c.SyntheticNodes.Connections(ctx, "", internet, "", filter)
		}},
		{"getIntranetNodeConnections", "SyntheticNodes.Connections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.Connections(ctx, "", intranet, "n1", ports.SyntheticConnectionFilter{})
			_, _, _ = c.SyntheticNodes.Connections(ctx, "", intranet, "n1", filter)
		}},
		{"deleteInternetNodeConnections", "SyntheticNodes.DeleteConnections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.DeleteConnections(ctx, "", internet, "", filter)
		}},
		{"deleteInternetNodeConnections", "SyntheticNodes.DeleteAllConnections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.DeleteAllConnections(ctx, "", internet, "")
		}},
		{"deleteIntranetNodeConnections", "SyntheticNodes.DeleteConnections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.DeleteConnections(ctx, "", intranet, "n1", filter)
		}},
		{"deleteIntranetNodeConnections", "SyntheticNodes.DeleteAllConnections", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.DeleteAllConnections(ctx, "", intranet, "n1")
		}},
		{"getL2Vpns", "SyntheticNodes.List", func(ctx context.Context, c *Client) { _, _, _ = c.SyntheticNodes.List(ctx, "", l2vpn) }},
		{"getL2Vpn", "SyntheticNodes.Get", func(ctx context.Context, c *Client) { _, _, _ = c.SyntheticNodes.Get(ctx, "", l2vpn, "v2") }},
		{"deleteL2Vpn", "SyntheticNodes.Delete", func(ctx context.Context, c *Client) { _, _ = c.SyntheticNodes.Delete(ctx, "", l2vpn, "v2") }},
		{"patchL2Vpn", "SyntheticNodes.SetQuery", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.SetQuery(ctx, "", l2vpn, "v2", "q1")
		}},
		{"patchIntranetNode", "SyntheticNodes.SetQuery", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.SetQuery(ctx, "", intranet, "n1", "q1")
		}},
		// The synthesized request sets both query and queryId, which Start refuses; a query alone is sent.
		{"addNqeQueryExecution", "NQE.Start", func(ctx context.Context, c *Client) {
			_, _, _ = c.NQE.Start(ctx, "", "", ports.NQEExecutionRequest{Query: "foreach d in network.devices select {name: d.name}"})
		}},
		{"putCveIndex", "CVEIndex.Put", func(ctx context.Context, c *Client) {
			_, _ = c.CVEIndex.Put(ctx, &ports.CVEIndexDownload{Gzip: pubAPIGzip()})
		}},
		{"stopCollectorTask", "CollectorTasks.Stop", func(ctx context.Context, c *Client) {
			_, _ = c.CollectorTasks.Stop(ctx, "t1", "CANCEL", "")
			_, _ = c.CollectorTasks.Stop(ctx, "t1", "SKIP", "n")
		}},
		// getCollectorTasks declares no networkId, so the table call names no network.
		{"getCollectorTasks", "CollectorTasks.List", func(ctx context.Context, c *Client) {
			_, _, _ = c.CollectorTasks.List(ctx, ports.CollectorTaskListOptions{})
			limit := int32(5)
			_, _, _ = c.CollectorTasks.List(ctx, ports.CollectorTaskListOptions{Statuses: []string{"RUNNING", "QUEUED"}, Limit: &limit})
		}},
		{"getEndpointProfiles", "Endpoints.ListProfiles", func(ctx context.Context, c *Client) { _, _, _ = c.Endpoints.ListProfiles(ctx, "") }},
		{"getNetworkEndpoint", "Endpoints.Get", func(ctx context.Context, c *Client) {
			_, _, _ = c.Endpoints.Get(ctx, "", "e1")
			_, _, _ = c.Endpoints.Get(ctx, "", "e1", "tags")
		}},
		{"getClassicDevice", "ClassicDevices.Get", func(ctx context.Context, c *Client) {
			_, _, _ = c.ClassicDevices.Get(ctx, "", "d1")
			_, _, _ = c.ClassicDevices.Get(ctx, "", "d1", "testResult")
		}},
		{"getSpecificClassicDevices", "ClassicDevices.GetMany", func(ctx context.Context, c *Client) {
			_, _, _ = c.ClassicDevices.GetMany(ctx, "", []string{"d1"})
			_, _, _ = c.ClassicDevices.GetMany(ctx, "", []string{"d1"}, "locationId")
		}},
		{"getDevice", "Devices.Get", func(ctx context.Context, c *Client) {
			_, _, _ = c.Devices.Get(ctx, "net1", "d1", "")
			_, _, _ = c.Devices.Get(ctx, "net1", "d1", "s1", "tags")
		}},
		{"getDevices", "Devices.List", func(ctx context.Context, c *Client) {
			_, _, _ = c.Devices.List(ctx, "net1", ports.DeviceListOptions{})
		}},
		{"getDeviceDiffs", "Devices.Diff", func(ctx context.Context, c *Client) {
			_, _, _ = c.Devices.Diff(ctx, "net1", "s1", "s2", ports.DeviceDiffOptions{})
			_, _, _ = c.Devices.Diff(ctx, "net1", "s1", "s2", ports.DeviceDiffOptions{ChangeTypes: []string{"ADDED"}, With: []string{"tags"}})
		}},
		{"getDeviceTags", "DeviceTags.List", func(ctx context.Context, c *Client) { _, _, _ = c.DeviceTags.List(ctx, "", "") }},
		{"getPaths", "Networks.Paths", func(ctx context.Context, c *Client) {
			_, _, _ = c.Networks.Paths(ctx, "", ports.PathSearchRequest{From: "d1", DstIP: "10.0.0.1", Intent: "PREFER_DELIVERED"})
		}},
		// The wire goldens pin one kind (l3vpn), so the other kinds' routes are recorded here (adjacent networks are not published).
		{"", "SyntheticNodes.List", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.List(ctx, "", ports.SyntheticAdjacentNetwork)
		}},
		{"", "SyntheticNodes.Get", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.Get(ctx, "", ports.SyntheticAdjacentNetwork, "a1")
		}},
		{"", "SyntheticNodes.Delete", func(ctx context.Context, c *Client) {
			_, _ = c.SyntheticNodes.Delete(ctx, "", ports.SyntheticAdjacentNetwork, "a1")
		}},
		{"", "SyntheticNodes.SetQuery", func(ctx context.Context, c *Client) {
			_, _, _ = c.SyntheticNodes.SetQuery(ctx, "", ports.SyntheticAdjacentNetwork, "a1", "q1")
		}},
		{"", "SyntheticNodes.ComputeQuery", func(ctx context.Context, c *Client) {
			for _, k := range []ports.SyntheticNodeKind{internet, intranet, l2vpn, ports.SyntheticL3VPN, ports.SyntheticAdjacentNetwork} {
				_, _, _ = c.SyntheticNodes.ComputeQuery(ctx, "", k, "q1")
			}
		}},
		{"", "SyntheticNodes.Backdate", func(ctx context.Context, c *Client) {
			for _, k := range []ports.SyntheticNodeKind{internet, intranet, l2vpn, ports.SyntheticL3VPN, ports.SyntheticAdjacentNetwork} {
				_, _ = c.SyntheticNodes.Backdate(ctx, "", k, "s1")
			}
		}},
		// The wire goldens' synthesized arguments fail these methods' own checks, so they send nothing there.
		{"", "Vulnerabilities.DetectionLogic", func(ctx context.Context, c *Client) {
			_, _, _ = c.Vulnerabilities.DetectionLogic(ctx, "CVE-2024-1234")
		}},
		{"", "CustomCommandGroups.Update", func(ctx context.Context, c *Client) {
			_, _ = c.CustomCommandGroups.Update(ctx, "", "g1", ports.CustomCommandGroupUpdate{Commands: []string{"show version"}})
		}},
		{"", "Webhooks.Create", func(ctx context.Context, c *Client) {
			_, _ = c.Webhooks.Create(ctx, ports.WebhookRequest{Name: "w1", URL: "https://example.test/hook"})
		}},
		{"", "Webhooks.TestNew", func(ctx context.Context, c *Client) {
			_, _, _ = c.Webhooks.TestNew(ctx, ports.WebhookRequest{Name: "w1", URL: "https://example.test/hook"})
		}},
		// The wire goldens send the placeholder for with, state, type, status and priority, which list their values.
		{"getClassicDevices", "ClassicDevices.List", func(ctx context.Context, c *Client) {
			_, _, _ = c.ClassicDevices.List(ctx, "")
			_, _, _ = c.ClassicDevices.List(ctx, "", "tags", "testResult")
		}},
		{"listNetworkSnapshots", "Snapshots.List", func(ctx context.Context, c *Client) {
			limit := int32(1)
			_, _, _ = c.Snapshots.List(ctx, "", ports.SnapshotListOptions{})
			_, _, _ = c.Snapshots.List(ctx, "", ports.SnapshotListOptions{State: "PROCESSED", Limit: &limit})
		}},
		{"listNetworkSnapshots", "Snapshots.ListDocument", func(ctx context.Context, c *Client) {
			limit := int32(1)
			_, _, _ = c.Snapshots.ListDocument(ctx, "net1", ports.SnapshotListOptions{})
			_, _, _ = c.Snapshots.ListDocument(ctx, "net1", ports.SnapshotListOptions{State: "PROCESSED", Limit: &limit})
		}},
		{"getChecks", "Checks.List", func(ctx context.Context, c *Client) {
			_, _, _ = c.Checks.List(ctx, "s1")
			_, _, _ = c.Checks.List(ctx, "s1", ports.CheckListOptions{Types: []string{"NQE"}, Statuses: []string{"FAIL"}, Priorities: []string{"HIGH"}})
		}},
		// On getChecks' method and path, with a valid type; its view=serviceNowIncidents is not a published parameter, so the
		// request matches no operation (op is empty) and stays preview, which is what the label must say.
		{"", "Integrations.ListCheckIncidents", func(ctx context.Context, c *Client) {
			_, _, _ = c.Integrations.ListCheckIncidents(ctx, "s1", []string{"NQE"})
		}},
		// createSnapshot declares no query parameter: an upload with no options sends none.
		{"createSnapshot", "Snapshots.Upload", func(ctx context.Context, c *Client) {
			_, _, _ = c.Snapshots.Upload(ctx, "", []ports.SnapshotUploadFile{{Name: "s.zip", Reader: strings.NewReader("PK")}}, ports.SnapshotUploadOptions{})
		}},
	}
	for _, kind := range []string{"CLI", "HTTP"} {
		kind := kind
		table = append(table, pubAPIArgCall{"create" + pubAPICase(kind) + "EndpointProfile", "Endpoints.CreateProfile", func(ctx context.Context, c *Client) {
			_, _, _ = c.Endpoints.CreateProfile(ctx, ports.EndpointProfileRequest{Type: kind, Name: "p1"})
		}})
	}
	for _, kind := range []string{"HTTP", "SNMP"} {
		kind := kind
		table = append(table,
			pubAPIArgCall{"create" + pubAPICase(kind) + "NetworkEndpoint", "Endpoints.Create", func(ctx context.Context, c *Client) {
				_, _, _ = c.Endpoints.Create(ctx, "", ports.NewNetworkEndpoint{Type: kind, Name: "e1", Host: "h1"})
			}},
			pubAPIArgCall{"create" + pubAPICase(kind) + "NetworkEndpoints", "Endpoints.AddBatch", func(ctx context.Context, c *Client) {
				_, _ = c.Endpoints.AddBatch(ctx, "", kind, endpoints(kind))
			}},
			pubAPIArgCall{"update" + pubAPICase(kind) + "NetworkEndpoint", "Endpoints.Patch", func(ctx context.Context, c *Client) {
				_, _ = c.Endpoints.Patch(ctx, "", "e1", kind, ports.EndpointPatch{Host: pubAPIStr("h2")})
			}},
		)
	}
	for _, kind := range []string{"CLI", "HTTP", "SNMP"} {
		kind := kind
		table = append(table, pubAPIArgCall{"update" + pubAPICase(kind) + "EndpointProfile", "Endpoints.UpdateProfile", func(ctx context.Context, c *Client) {
			_, _, _ = c.Endpoints.UpdateProfile(ctx, kind+"-1", ports.EndpointProfilePatch{Name: pubAPIStr("p2")})
		}})
	}
	return table
}

// pubAPICase turns "HTTP" into "Http", as the published operation ids spell the profile type.
func pubAPICase(kind string) string { return kind[:1] + strings.ToLower(kind[1:]) }

// pubAPIRecordCall calls fn once against a recording server, with the client the wire goldens use for mode, and returns
// every request it sent (method, escaped path, raw query).
func pubAPIRecordCall(t *testing.T, mode domain.AuthMode, fn func(ctx context.Context, c *Client)) []published.Request {
	t.Helper()
	var mu sync.Mutex
	var got []published.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, published.Request{Method: r.Method, Path: r.URL.EscapedPath(), RawQuery: r.URL.RawQuery})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	cfg := Config{BaseURL: server.URL, Username: "user", Password: "pass", NetworkID: "net1", AuthMode: mode, HTTPClient: privateHTTPClient()}
	switch mode {
	case domain.AuthModeBrowser:
		cfg.Username, cfg.Password = "", ""
		cfg.Cookies = []*http.Cookie{{Name: "SESSION", Value: "v1"}, {Name: "XSRF-TOKEN", Value: "v1"}}
	case domain.AuthModeNone:
		cfg.Username, cfg.Password = "", ""
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient(%q): %v", mode, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	func() {
		defer func() { _ = recover() }()
		fn(ctx, client)
	}()
	mu.Lock()
	defer mu.Unlock()
	return append([]published.Request(nil), got...)
}

// pubAPITableRequests runs every argument-table call (default principal) and returns its requests by symbol, with the
// set of symbols that have an entry.
func pubAPITableRequests(t *testing.T) (map[string][]published.Request, map[string]bool) {
	t.Helper()
	sent := map[string][]published.Request{}
	tabled := map[string]bool{}
	for _, e := range pubAPIArgTable() {
		tabled[e.symbol] = true
		sent[e.symbol] = append(sent[e.symbol], pubAPIRecordCall(t, "", e.call)...)
	}
	return sent, tabled
}

func pubAPIReadFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return data
}

func pubAPIOperations(t *testing.T) []published.Operation {
	t.Helper()
	_, ops, err := published.ParseOperations(pubAPIReadFile(t, "testdata/published_api.txt"))
	if err != nil {
		t.Fatalf("testdata/published_api.txt: %v", err)
	}
	if len(ops) == 0 {
		t.Fatalf("testdata/published_api.txt lists no operation")
	}
	return ops
}

// TestPublishedAPIHeaders: the generated files must name the stable pin of scripts/forward-pins (the build they were
// generated from), so a moved pin without a regenerated file fails here.
func TestPublishedAPIHeaders(t *testing.T) {
	problems := published.CheckHeaders(
		pubAPIReadFile(t, "scripts/forward-pins"),
		pubAPIReadFile(t, "testdata/published_api.txt"),
		pubAPIReadFile(t, "testdata/published_properties.txt"),
	)
	for _, p := range problems {
		t.Error(p.String())
	}
}

// TestPublishedOperationsAreSent: every published operation is claimed by a method that is seen to send it, or excluded
// with a reason. Each claimed method is called with the wire goldens' synthesized arguments under every principal, plus
// its argument-table calls, against a recording server; a claim holds only if one of those requests is the operation.
func TestPublishedOperationsAreSent(t *testing.T) {
	ops := pubAPIOperations(t)
	claims, err := published.ParseClaims(pubAPIReadFile(t, "testdata/published_operations.txt"))
	if err != nil {
		t.Fatalf("testdata/published_operations.txt: %v", err)
	}
	exclusions, err := published.ParseExclusions(pubAPIReadFile(t, "testdata/published_excluded.txt"))
	if err != nil {
		t.Fatalf("testdata/published_excluded.txt: %v", err)
	}
	if len(claims) == 0 {
		t.Fatalf("testdata/published_operations.txt claims nothing")
	}
	sent, _ := pubAPITableRequests(t)
	symbols := map[string]bool{}
	for _, c := range claims {
		symbols[c.Symbol] = true
	}
	names := make([]string, 0, len(symbols))
	for s := range symbols {
		names = append(names, s)
	}
	sort.Strings(names)
	for _, symbol := range names {
		symbol := symbol
		for _, mode := range []domain.AuthMode{"", domain.AuthModeService, domain.AuthModeBrowser, domain.AuthModeNone} {
			sent[symbol] = append(sent[symbol], pubAPIRecordCall(t, mode, func(_ context.Context, c *Client) {
				callManifestSymbol(t, c, symbol)
			})...)
		}
	}
	for _, p := range published.EvaluateCoverage(ops, claims, exclusions, sent) {
		t.Error(p.String())
	}
}

// pubAPIGoldenRequests reads every request of testdata/wire_golden.txt and wire_golden_added.txt with its symbol. A
// section's symbol is taken as written: it need not be a Client method.
func pubAPIGoldenRequests(t *testing.T) []published.Recorded {
	t.Helper()
	var out []published.Recorded
	for _, name := range []string{"testdata/wire_golden.txt", "testdata/wire_golden_added.txt"} {
		symbol := ""
		for _, line := range strings.Split(string(pubAPIReadFile(t, name)), "\n") {
			if s, ok := strings.CutPrefix(line, "== "); ok {
				symbol = strings.TrimSpace(s)
				continue
			}
			fields := strings.Fields(line)
			if symbol == "" || len(fields) < 3 || !strings.HasPrefix(fields[0], "mode=") {
				continue
			}
			path, query, _ := strings.Cut(fields[2], "?")
			out = append(out, published.Recorded{Symbol: symbol, Request: published.Request{Method: fields[1], Path: path, RawQuery: query}})
		}
	}
	if len(out) == 0 {
		t.Fatalf("the wire goldens hold no request")
	}
	return out
}

// TestPublishedAPILabels: every coverage_manifest.json entry's api label (and api_experimental) is the one its recorded
// requests imply: the wire-golden requests of its symbols plus their argument-table requests. -update-api-labels writes
// the computed labels into the manifest; without it the manifest is never written.
func TestPublishedAPILabels(t *testing.T) {
	ops := pubAPIOperations(t)
	manifest := pubAPIReadFile(t, "coverage_manifest.json")
	entries, err := published.ParseManifestEntries(manifest)
	if err != nil {
		t.Fatal(err)
	}
	unrecorded, err := published.ParseUnrecorded(pubAPIReadFile(t, "testdata/label_unrecorded.txt"))
	if err != nil {
		t.Fatalf("testdata/label_unrecorded.txt: %v", err)
	}
	recorded := pubAPIGoldenRequests(t)
	tableSent, tabled := pubAPITableRequests(t)
	tableSymbols := make([]string, 0, len(tableSent))
	for s := range tableSent {
		tableSymbols = append(tableSymbols, s)
	}
	sort.Strings(tableSymbols)
	for _, s := range tableSymbols {
		for _, r := range tableSent[s] {
			recorded = append(recorded, published.Recorded{Symbol: s, Request: r, Table: true})
		}
	}
	results, problems := published.EvaluateLabels(ops, entries, recorded, tabled, unrecorded)
	if *updateAPILabels {
		out, err := published.ApplyLabels(manifest, results)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("coverage_manifest.json", out, 0o644); err != nil {
			t.Fatal(err)
		}
		// What the labels cannot fix (an unlisted unrecorded entry, a missing table entry) is still reported.
		if entries, err = published.ParseManifestEntries(out); err != nil {
			t.Fatal(err)
		}
		_, problems = published.EvaluateLabels(ops, entries, recorded, tabled, unrecorded)
	}
	reported := map[string]bool{} // one golden request is recorded once per principal; name it once
	for _, p := range problems {
		if s := p.String(); !reported[s] {
			reported[s] = true
			t.Error(s)
		}
	}
}

// Every argument-table entry must send a request, and one that names a published operation must really send it: otherwise a typo in op, or a change that
// moves the call off the operation, would leave the table claiming coverage it no longer records.
func TestPublishedAPIArgTableSendsItsOperations(t *testing.T) {
	ops := pubAPIOperations(t)
	byID := map[string]published.Operation{}
	for _, op := range ops {
		byID[op.ID] = op
	}
	named := 0
	for _, e := range pubAPIArgTable() {
		// Every entry must send something, or it records nothing for the labels (an argument check refusing it).
		reqs := pubAPIRecordCall(t, "", e.call)
		if len(reqs) == 0 {
			t.Errorf("argument-table entry %s (op %q) sent no request", e.symbol, e.op)
			continue
		}
		if e.op == "" {
			continue
		}
		named++
		if _, ok := byID[e.op]; !ok {
			t.Errorf("argument-table entry %s names %s, which is not a published operation", e.symbol, e.op)
			continue
		}
		sent := false
		for _, req := range reqs {
			for _, m := range published.Match(ops, req) {
				sent = sent || m.ID == e.op
			}
		}
		if !sent {
			t.Errorf("argument-table entry %s names %s, but none of its requests matches it", e.symbol, e.op)
		}
	}
	if named == 0 {
		t.Fatalf("no argument-table entry names an operation; the check proves nothing")
	}
}
