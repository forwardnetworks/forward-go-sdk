package forward

import (
	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
)

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ComputeQuery is SetQuery's dry run: it POSTs the compute action on each
// kind's own route (the internet node has no collection, so its node route)
// and changes nothing. The result is the same {connections, error} shape a
// node's queryResult carries.
func TestSyntheticNodesComputeQueryPerKind(t *testing.T) {
	t.Parallel()

	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Query().Get("action") != "computeNqeBasedConnections" || r.URL.Query().Get("queryId") != "FQ_abc" {
			t.Errorf("request = %s %s", r.Method, r.URL.RequestURI())
		}
		seen = append(seen, r.URL.Path)
		_, _ = io.WriteString(w, `{"connections":[{"uplinkPort":{"device":"r1","port":"e1"},"source":"NQE"}]}`)
	}))
	defer server.Close()
	client := newTestClient(t, server.URL).ForNetwork("n1")

	want := map[domain.SyntheticNodeKind]string{
		domain.SyntheticInternet:        "/api/networks/n1/internet-node",
		domain.SyntheticIntranet:        "/api/networks/n1/intranet-nodes",
		domain.SyntheticL3VPN:           "/api/networks/n1/l3-vpns",
		domain.SyntheticL2VPN:           "/api/networks/n1/l2-vpns",
		domain.SyntheticAdjacentNetwork: "/api/networks/n1/adjacent-networks",
	}
	for kind, path := range want {
		seen = nil
		got, _, err := client.SyntheticNodes.ComputeQuery(context.Background(), "", kind, " FQ_abc ")
		if err != nil || len(seen) != 1 || seen[0] != path || len(got.Connections) != 1 || got.Error != nil {
			t.Errorf("%s: path %v, result %+v, err %v", kind, seen, got, err)
		}
	}
	if _, _, err := client.SyntheticNodes.ComputeQuery(context.Background(), "", domain.SyntheticL3VPN, " "); err == nil {
		t.Fatal("an empty query ID must be refused locally")
	}
}

// A query of the wrong row type is not an HTTP error: Forward reports it in
// the result, and the caller must look there.
func TestSyntheticNodesComputeQueryReportsTheQueryError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"error":{"errorMsg":"NQE query Q_1 is invalid for this synthetic device connection type.","status":"COLUMN_DATATYPE_MISMATCH"}}`)
	}))
	defer server.Close()

	got, _, err := newTestClient(t, server.URL).SyntheticNodes.ComputeQuery(context.Background(), "n1", domain.SyntheticL2VPN, "Q_1")
	if err != nil || got.Error == nil || got.Error.Status != "COLUMN_DATATYPE_MISMATCH" || len(got.Connections) != 0 {
		t.Fatalf("result = %+v, err = %v", got, err)
	}
}

// SyntheticDeviceController.getNqeType maps each kind to the device type
// Forward filters queries by; anything else is a 400 there, so it is refused
// here first.
func TestSyntheticNodesCompatibleQueries(t *testing.T) {
	t.Parallel()

	var gotType, gotNetwork string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/synthetic-device-queries" {
			t.Errorf("path = %s", r.URL.Path)
		}
		gotType, gotNetwork = r.URL.Query().Get("type"), r.URL.Query().Get("networkId")
		_, _ = io.WriteString(w, `{"queries":[{"queryId":"Q_abc","path":"/synthetic/vpn connections"}]}`)
	}))
	defer server.Close()
	client := newTestClient(t, server.URL).ForNetwork("n1")

	for kind, deviceType := range map[domain.SyntheticNodeKind]string{
		domain.SyntheticInternet: "INTERNET", domain.SyntheticIntranet: "INTRANET", domain.SyntheticL3VPN: "L3VPN",
		domain.SyntheticL2VPN: "L2VPN", domain.SyntheticAdjacentNetwork: "ADJACENT_NETWORK",
	} {
		got, _, err := client.SyntheticNodes.CompatibleQueries(context.Background(), "", kind)
		if err != nil || gotType != deviceType || gotNetwork != "n1" || len(got) != 1 || got[0].QueryID != "Q_abc" || got[0].Path != "/synthetic/vpn connections" {
			t.Errorf("%s: type=%q network=%q got=%+v err=%v", kind, gotType, gotNetwork, got, err)
		}
	}
	if _, _, err := client.SyntheticNodes.CompatibleQueries(context.Background(), "", domain.SyntheticNodeKind("wan-circuit")); err == nil {
		t.Fatal("a kind Forward has no query type for must be refused")
	}
}

// L2 VPN connections and adjacent networks' ownedSubnets are not modelled, so
// writing either back would drop them. Put refuses, and sends nothing.
func TestSyntheticNodesPutRefusesUnmodelledKinds(t *testing.T) {
	t.Parallel()

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := newTestClient(t, server.URL).ForNetwork("n1")

	for _, kind := range []domain.SyntheticNodeKind{domain.SyntheticL2VPN, domain.SyntheticAdjacentNetwork} {
		_, err := client.SyntheticNodes.Put(context.Background(), "", kind, "x", domain.SyntheticNode{Name: "x"})
		if err == nil || !strings.Contains(err.Error(), "SetQuery") {
			t.Errorf("%s: err = %v, want a refusal pointing at SetQuery", kind, err)
		}
	}
	if calls != 0 {
		t.Fatalf("a refused Put still sent %d request(s)", calls)
	}
}

// The shape is Forward's InternetConnectionSuggestions record: the gateway
// details are unwrapped into the suggestion.
func TestSyntheticNodesInternetConnectionSuggestions(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/networks/n1/internet-node/connection-suggestions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"suggestions":[
		  {"uplinkInterface":"edge-1 eth0","uplinkInterfaceDescription":"to ISP","vlan":12,"gatewayInterface":"isp-gw ge-0/0/0"},
		  {"uplinkInterface":"edge-2 eth0"}]}`)
	}))
	defer server.Close()

	got, _, err := newTestClient(t, server.URL).SyntheticNodes.InternetConnectionSuggestions(context.Background(), "n1")
	if err != nil || len(got) != 2 || got[0].VLAN == nil || *got[0].VLAN != 12 || got[0].GatewayInterface != "isp-gw ge-0/0/0" ||
		got[1].VLAN != nil || got[1].GatewayInterface != "" {
		t.Fatalf("suggestions = %+v, err = %v", got, err)
	}
}

// With nothing to suggest Forward sends {} -- its suggestions record is
// @JsonInclude(NON_EMPTY), so the empty list is dropped with its key -- and
// that is "no suggestions", not a decode failure (seen live on Forward
// 1.0.0-260929). A body that is neither an object nor an array, or an object
// carrying some other key, still fails.
func TestSyntheticNodesInternetConnectionSuggestionsEmptyShapes(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]int{
		`{}`:                   0,
		`{"suggestions":[]}`:   0,
		`{"suggestions":null}`: 0,
		`{"suggestions":[{"uplinkInterface":"edge-1 eth0"}]}`: 1,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, body)
		}))
		got, _, err := newTestClient(t, server.URL).SyntheticNodes.InternetConnectionSuggestions(context.Background(), "n1")
		server.Close()
		if err != nil || len(got) != want {
			t.Errorf("%s: %d suggestions, err %v; want %d and no error", body, len(got), err, want)
		}
	}
	for _, body := range []string{`"not a list"`, `{"error":"forbidden"}`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, body)
		}))
		_, _, err := newTestClient(t, server.URL).SyntheticNodes.InternetConnectionSuggestions(context.Background(), "n1")
		server.Close()
		if err == nil {
			t.Errorf("%s must still fail to decode", body)
		}
	}
}

// Forward's internet-node PUT replaces the whole node and reads an absent
// translations or subnetsToExclude as empty, so a node read and written back
// must carry both, or the exclusions and NAT entries are silently wiped.
func TestInternetNodeRoundTripKeepsTranslationsAndExcludedSubnets(t *testing.T) {
	t.Parallel()

	var putBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"name":"internet","connections":[],"translations":[{"insideAddress":"10.0.0.1","outsideAddress":"1.1.1.1"}],"subnetsToExclude":["8.8.8.0/24"]}`)
			return
		}
		b, _ := io.ReadAll(r.Body)
		putBody = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := newTestClient(t, server.URL).ForNetwork("n1")

	node, _, err := client.SyntheticNodes.GetInternetNode(context.Background(), "")
	if err != nil || len(node.Translations) != 1 || node.Translations[0].OutsideAddress != "1.1.1.1" || len(node.SubnetsToExclude) != 1 {
		t.Fatalf("GetInternetNode() = %+v, %v", node, err)
	}
	if _, err := client.SyntheticNodes.PutInternetNode(context.Background(), "", *node); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(putBody, `"subnetsToExclude":["8.8.8.0/24"]`) || !strings.Contains(putBody, `"insideAddress":"10.0.0.1"`) {
		t.Fatalf("the PUT dropped internet-node fields: %s", putBody)
	}
}

// The PATCH carries only subnetsToExclude: Forward leaves every absent field
// alone. An empty slice sends [] (clear), because Forward reads null or absent
// as "unchanged"; nil is refused so a clear is never an accident.
func TestSyntheticNodesSetInternetExcludedSubnets(t *testing.T) {
	t.Parallel()

	var method, path, body string
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		method, path = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, `{"name":"internet","connections":[],"subnetsToExclude":["8.8.8.0/24"]}`)
	}))
	defer server.Close()
	client := newTestClient(t, server.URL).ForNetwork("n1")

	got, _, err := client.SyntheticNodes.SetInternetExcludedSubnets(context.Background(), "", []string{" 8.8.8.0/24 ", ""})
	if err != nil || method != http.MethodPatch || path != "/api/networks/n1/internet-node" || body != `{"subnetsToExclude":["8.8.8.0/24"]}` || len(got.SubnetsToExclude) != 1 {
		t.Fatalf("%s %s %s -> %+v, %v", method, path, body, got, err)
	}
	if _, _, err := client.SyntheticNodes.SetInternetExcludedSubnets(context.Background(), "", []string{}); err != nil || body != `{"subnetsToExclude":[]}` {
		t.Fatalf("an empty slice must send []: %s %v", body, err)
	}
	before := calls
	if _, _, err := client.SyntheticNodes.SetInternetExcludedSubnets(context.Background(), "", nil); err == nil || calls != before {
		t.Fatalf("nil must be refused without a request (err=%v)", err)
	}
}
