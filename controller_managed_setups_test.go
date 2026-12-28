package forward

import (
	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
)

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A list this client cannot read is NOT an empty list. Forward wraps setups
// as {"setups": [...]}, but an under-read here does not error -- it returns
// nothing, which reads as "no setup exists" and sends the caller into a
// create that collides with the setup sitting right there:
// "Controller-managed setup named 'sdwan' already exists in network",
// measured on cs-lab network 3150.
func TestControllerManagedSetupsListAcceptsForwardsEnvelopes(t *testing.T) {
	for name, body := range map[string]string{
		"setups wrapper": `{"setups":[{"name":"sdwan","controllers":[{"name":"vmanage"}]}]}`,
		"bare array":     `[{"name":"sdwan","controllers":[{"name":"vmanage"}]}]`,
		"data wrapper":   `{"data":[{"name":"sdwan","controllers":[{"name":"vmanage"}]}]}`,
	} {
		c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		})
		got, _, err := c.ControllerManagedSetups.List(context.Background(), "net-1")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(got) != 1 || got[0].Name != "sdwan" || len(got[0].Controllers) != 1 {
			t.Fatalf("%s: got %+v", name, got)
		}
	}
}

// An unreadable body must be an ERROR, never an empty list. This is the
// property the whole reconciliation rests on: an empty list means "no setup
// exists" and sends the caller into a create, so a misread body is how a
// drifted setup survives forever.
func TestControllerManagedSetupsListRefusesBodiesItCannotRead(t *testing.T) {
	for name, body := range map[string]string{
		"an HTML login page":       `<html>login</html>`,
		"an error object":          `{"error":"forbidden"}`,
		"an object with no setups": `{"unexpected":[]}`,
	} {
		c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(body))
		})
		if _, _, err := c.ControllerManagedSetups.List(context.Background(), "net-1"); err == nil {
			t.Errorf("%s was accepted as an empty setup list", name)
		}
	}
	// Genuinely empty stays empty, and is not an error.
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"setups":[]}`))
	})
	got, _, err := c.ControllerManagedSetups.List(context.Background(), "net-1")
	if err != nil || len(got) != 0 {
		t.Fatalf("an empty list must be empty and not an error: %v %v", got, err)
	}
}

// Delete is idempotent, and neither call may escape to the collection.
func TestControllerManagedSetupDeleteIsIdempotentAndScoped(t *testing.T) {
	var path string
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(http.StatusNotFound)
	})
	if _, err := c.ControllerManagedSetups.Delete(context.Background(), "net-1", "sdwan"); err != nil {
		t.Fatalf("404 must be success: %v", err)
	}
	if path != "/api/networks/net-1/controller-managed-setups/sdwan" {
		t.Fatalf("path was %q", path)
	}
	if _, err := c.ControllerManagedSetups.Delete(context.Background(), "net-1", "  "); err == nil {
		t.Fatal("an empty setup name must be refused, not deleted as a collection")
	}
}

// A setup with no controllers is meaningless and Forward requires them, so it
// is refused where the message can say so.
func TestControllerManagedSetupCreateRequiresNameAndControllers(t *testing.T) {
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"sdwan"}`))
	})
	ctx := context.Background()
	if _, _, err := c.ControllerManagedSetups.Create(ctx, "net-1", domain.NewControllerManagedSetup{Controllers: []domain.ControllerDevice{{Name: "v"}}}); err == nil {
		t.Fatal("an empty name must be refused")
	}
	if _, _, err := c.ControllerManagedSetups.Create(ctx, "net-1", domain.NewControllerManagedSetup{Name: "sdwan"}); err == nil {
		t.Fatal("a setup with no controllers must be refused")
	}
	if _, _, err := c.ControllerManagedSetups.Create(ctx, "net-1", domain.NewControllerManagedSetup{
		Name: "sdwan", Controllers: []domain.ControllerDevice{{Name: "vmanage", Type: "cisco_vmanage", Host: "10.0.0.1"}},
	}); err != nil {
		t.Fatalf("valid create: %v", err)
	}
}

// The three JsonProp states must survive the round trip. Forward's patch DTO
// distinguishes ABSENT (leave the stored guests alone) from an empty list
// (delete every guest), and a Go slice cannot express both -- so the field is
// a pointer, and this test is here because getting it wrong deletes guests on
// a patch that meant to change nothing.
func TestControllerManagedSetupPatchDistinguishesAbsentFromEmpty(t *testing.T) {
	for name, tc := range map[string]struct {
		patch    domain.ControllerManagedSetupPatch
		wantBody string
	}{
		"absent leaves the stored guests alone": {
			patch:    domain.ControllerManagedSetupPatch{},
			wantBody: `{}`,
		},
		"an empty list clears every guest": {
			patch:    domain.ControllerManagedSetupPatch{ManagedDevices: &[]domain.ManagedDevice{}},
			wantBody: `{"managedDevices":[]}`,
		},
		"a populated list replaces them": {
			patch: domain.ControllerManagedSetupPatch{ManagedDevices: &[]domain.ManagedDevice{{
				Name: "cdg-vedge01", Type: "cisco_ios_xe_ssh",
				Host: "service-cdg-vedge01.example.svc.cluster.local", CLICredentialID: "L-77",
			}}},
			wantBody: `{"managedDevices":[{"name":"cdg-vedge01","type":"cisco_ios_xe_ssh",` +
				`"host":"service-cdg-vedge01.example.svc.cluster.local","cliCredentialId":"L-77"}]}`,
		},
	} {
		var gotBody, gotMethod, gotPath string
		c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath = r.Method, r.URL.Path
			raw, _ := io.ReadAll(r.Body)
			gotBody = strings.TrimSpace(string(raw))
			_, _ = w.Write([]byte(`{"name":"sdwan","controllers":[{"name":"vsmart"}]}`))
		})
		out, _, err := c.ControllerManagedSetups.Patch(context.Background(), "net-1", "sdwan", tc.patch)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if gotMethod != http.MethodPatch {
			t.Errorf("%s: method %s, want PATCH", name, gotMethod)
		}
		if want := "/api/networks/net-1/controller-managed-setups/sdwan"; gotPath != want {
			t.Errorf("%s: path %q, want %q", name, gotPath, want)
		}
		if gotBody != tc.wantBody {
			t.Errorf("%s: body\n got %s\nwant %s", name, gotBody, tc.wantBody)
		}
		if out == nil || out.Name != "sdwan" {
			t.Errorf("%s: decoded setup %+v", name, out)
		}
	}
}

// A setup read back with guests must carry them, and one without must not
// invent an empty list -- "this setup has no guests declared" is the state the
// whole feature turns on, and it is how a re-sync knows there is work to do.
func TestControllerManagedSetupCarriesManagedDevices(t *testing.T) {
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"setups":[
			{"name":"sdwan","controllers":[{"name":"vsmart","type":"cisco_sdwan_vsmart_ssh"}],
			 "managedDevices":[{"name":"cdg-vedge01","type":"cisco_ios_xe_ssh","host":"h1","cliCredentialId":"L-77"}]},
			{"name":"bare","controllers":[{"name":"vsmart2"}]}]}`))
	})
	got, _, err := c.ControllerManagedSetups.List(context.Background(), "net-1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d setups", len(got))
	}
	if len(got[0].ManagedDevices) != 1 {
		t.Fatalf("guests not carried: %+v", got[0])
	}
	guest := got[0].ManagedDevices[0]
	if guest.Name != "cdg-vedge01" || guest.Type != "cisco_ios_xe_ssh" || guest.CLICredentialID != "L-77" {
		t.Fatalf("guest decoded wrong: %+v", guest)
	}
	if got[1].ManagedDevices != nil {
		t.Fatalf("a setup with no managedDevices must decode as nil, got %+v", got[1].ManagedDevices)
	}
}

// The create body must carry guests when it has them and omit the key entirely
// when it does not: Forward treats an absent managedDevices as "controller-only
// setup", which is exactly what every setup Skyforge has created so far is.
func TestNewControllerManagedSetupOmitsGuestsWhenThereAreNone(t *testing.T) {
	for name, tc := range map[string]struct {
		in      domain.NewControllerManagedSetup
		wantSub string
		absent  bool
	}{
		"no guests": {
			in:     domain.NewControllerManagedSetup{Name: "sdwan", Controllers: []domain.ControllerDevice{{Name: "vsmart", Host: "h"}}},
			absent: true,
		},
		"with guests": {
			in: domain.NewControllerManagedSetup{
				Name:           "sdwan",
				Controllers:    []domain.ControllerDevice{{Name: "vsmart", Host: "h"}},
				ManagedDevices: []domain.ManagedDevice{{Name: "cdg-vedge01", Type: "cisco_ios_xe_ssh", Host: "h2", CLICredentialID: "L-77"}},
			},
			wantSub: `"managedDevices":[{"name":"cdg-vedge01","type":"cisco_ios_xe_ssh","host":"h2","cliCredentialId":"L-77"}]`,
		},
	} {
		var gotBody string
		c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			gotBody = string(raw)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"name":"sdwan","controllers":[{"name":"vsmart"}]}`))
		})
		if _, _, err := c.ControllerManagedSetups.Create(context.Background(), "net-1", tc.in); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if tc.absent {
			if strings.Contains(gotBody, "managedDevices") {
				t.Errorf("%s: body must omit managedDevices, got %s", name, gotBody)
			}
			continue
		}
		if !strings.Contains(gotBody, tc.wantSub) {
			t.Errorf("%s: body\n got %s\nwant substring %s", name, gotBody, tc.wantSub)
		}
	}
}

// A setup is pinned to one collector, so moving it (or unpinning it back to the
// network's default) has to be possible without delete and recreate. Forward's
// patch treats an absent collectorId as "keep", a value as "replace" and an
// explicit null as "use the default", and the SDK must be able to say all three.
func TestControllerManagedPatchCollector(t *testing.T) {
	t.Parallel()

	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		_, _ = w.Write([]byte(`{"name":"sdwan"}`))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	ctx := context.Background()

	for _, patch := range []domain.ControllerManagedSetupPatch{
		{CollectorID: "C4"},
		{ClearCollector: true},
		{ManagedDevices: &[]domain.ManagedDevice{}},
		{ManagedDevices: &[]domain.ManagedDevice{}, ClearCollector: true},
	} {
		if _, _, err := client.ControllerManagedSetups.Patch(ctx, "5", "sdwan", patch); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{`{"collectorId":"C4"}`, `{"collectorId":null}`, `{"managedDevices":[]}`, `{"collectorId":null,"managedDevices":[]}`}
	for i := range want {
		if bodies[i] != want[i] {
			t.Errorf("body %d = %s, want %s", i, bodies[i], want[i])
		}
	}
	sent := len(bodies)
	if _, _, err := client.ControllerManagedSetups.Patch(ctx, "5", "sdwan", domain.ControllerManagedSetupPatch{CollectorID: "C4", ClearCollector: true}); err == nil || len(bodies) != sent {
		t.Fatal("setting and clearing the collector together must be refused before the request")
	}
}

// TestControllerDeviceSendsHTTPCredentialAndPort pins the connection fields an API-collected controller needs (a Versa
// Director logs in with an HTTP credential, not a CLI one): they reach the wire under Forward's DeviceSetup names, and are
// absent when unset so auto-association stays possible.
func TestControllerDeviceSendsHTTPCredentialAndPort(t *testing.T) {
	t.Parallel()
	port := int32(9182)
	raw, err := json.Marshal(domain.ControllerDevice{Name: "versa-dir", Type: "versa_director_api", Host: "10.0.0.5", Port: &port, HTTPCredentialID: "H-5", JumpServerID: "J-1"})
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal(raw, &sent); err != nil || sent["port"] != float64(9182) || sent["httpCredentialId"] != "H-5" || sent["jumpServerId"] != "J-1" {
		t.Fatalf("controller = %s, want port, httpCredentialId and jumpServerId", raw)
	}

	if bare, _ := json.Marshal(domain.ControllerDevice{Name: "c"}); strings.Contains(string(bare), "httpCredentialId") || strings.Contains(string(bare), "port") {
		t.Fatalf("unset connection fields were sent: %s", bare)
	}
	var back domain.ManagedDevice
	if err := json.Unmarshal([]byte(`{"name":"g","httpCredentialId":"H-2","cliCredential2Id":"PM-1","cliCredential3Id":"EM-1","port":22}`), &back); err != nil || back.HTTPCredentialID != "H-2" || back.CLICredential2ID != "PM-1" || back.CLICredential3ID != "EM-1" || back.Port == nil || *back.Port != 22 {
		t.Fatalf("managed device = %#v, %v", back, err)
	}
}

// TestControllerManagedEntriesSendOptionsFlat pins the wire form of the collection options: Forward unwraps DeviceSetup and
// DeviceSetupMeta into the entry, so BGP and SNMP options are flat, and the deprecated nested values are folded into them
// rather than sent as objects Forward ignores.
func TestControllerManagedEntriesSendOptionsFlat(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(domain.ManagedDevice{
		Name: "g", Note: "edge", PaginationMode: "DISABLE_PAGINATION", Prompt: "*#", PromptResponse: "y",
		BGPAdvertisementCollectionOptions: &domain.BGPCollectionOptions{CollectBGPAdvertisements: true, TableType: "ADJ_RIB_IN", PeerType: "EBGP"},
		SNMPCollectionConfig:              &domain.SNMPCollectionConfig{EnableSNMPCollection: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"name": "g", "note": "edge", "paginationMode": "DISABLE_PAGINATION", "prompt": "*#", "promptResponse": "y",
		"collectBgpAdvertisements": true, "bgpTableType": "ADJ_RIB_IN", "bgpPeerType": "EBGP", "enableSnmpCollection": true}
	if len(sent) != len(want) {
		t.Fatalf("sent %s, want exactly %v (no nested objects)", raw, want)
	}
	for k, v := range want {
		if sent[k] != v {
			t.Errorf("%s = %v, want %v", k, sent[k], v)
		}
	}
	// A flat value the caller set wins over the deprecated nested one.
	flat, _ := json.Marshal(domain.ControllerDevice{Name: "c", BGPTableType: "BOTH", BGPAdvertisementCollectionOptions: &domain.BGPCollectionOptions{TableType: "ADJ_RIB_IN"}})
	if !strings.Contains(string(flat), `"bgpTableType":"BOTH"`) {
		t.Fatalf("flat field overridden: %s", flat)
	}
	var back domain.ControllerDevice
	if err := json.Unmarshal([]byte(`{"name":"apic","collect":false,"ndoName":"ndo1","enableSnmpCollection":true,"highCpuUsage":0.8}`), &back); err != nil || back.Collect == nil || *back.Collect || back.NDOName != "ndo1" || back.EnableSNMPCollection == nil || back.HighCPUUsage == nil {
		t.Fatalf("controller = %#v, %v", back, err)
	}
}

// TestControllerManagedMemberPatchWire pins the per-device PATCH routes: lower-cased setup, the device name as given, the
// body being only what the patch states (so unmodelled properties are untouched), and a collector refused up front.
func TestControllerManagedMemberPatchWire(t *testing.T) {
	t.Parallel()
	var method, uri, body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		method, uri, body = r.Method, r.RequestURI, string(b)
		_, _ = w.Write([]byte(`{"name":"versa-dir","httpCredentialId":"H-7"}`))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	ctx := context.Background()
	got, _, err := client.ControllerManagedSetups.PatchController(ctx, "7", "Fabric1", "versa-dir", domain.ClassicDevicePatch{HTTPCredentialID: domain.Ptr("H-7")})
	if err != nil || got.HTTPCredentialID != "H-7" {
		t.Fatalf("PatchController = %#v, %v", got, err)
	}
	if method != http.MethodPatch || uri != "/api/networks/7/controller-managed-setups/fabric1/controllers/versa-dir" || body != `{"httpCredentialId":"H-7"}` {
		t.Fatalf("request = %s %s %s", method, uri, body)
	}
	if _, _, err := client.ControllerManagedSetups.PatchManagedDevice(ctx, "7", "fabric1", "g1", domain.ClassicDevicePatch{Note: domain.Ptr("x"), Clear: []string{"port"}}); err != nil {
		t.Fatal(err)
	}
	if uri != "/api/networks/7/controller-managed-setups/fabric1/managed-devices/g1" || body != `{"note":"x","port":null}` {
		t.Fatalf("managed request = %s %s", uri, body)
	}
	uri = ""
	if _, _, err := client.ControllerManagedSetups.PatchController(ctx, "7", "fabric1", "c", domain.ClassicDevicePatch{CollectorID: domain.Ptr("C1")}); err == nil || uri != "" {
		t.Fatalf("collector patch err=%v, sent %q; want a refusal before any request", err, uri)
	}
}

// TestControllerManagedSetupPatchControllers pins the controller list in a setup patch: whole entries with the deprecated
// nested options folded flat (Skyforge's path), and an empty list refused before sending because Forward answers 400.
func TestControllerManagedSetupPatchControllers(t *testing.T) {
	t.Parallel()
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"name":"fabric1","controllers":[{"name":"apic"}]}`))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	ctx := context.Background()
	controllers := []domain.ControllerDevice{{Name: "apic", HTTPCredentialID: "H-1", SNMPCollectionConfig: &domain.SNMPCollectionConfig{EnableSNMPCollection: true}}}
	if _, _, err := client.ControllerManagedSetups.Patch(ctx, "7", "fabric1", domain.ControllerManagedSetupPatch{Controllers: &controllers}); err != nil {
		t.Fatal(err)
	}
	if body != `{"controllers":[{"name":"apic","httpCredentialId":"H-1","enableSnmpCollection":true}]}` {
		t.Fatalf("body = %s", body)
	}
	body = ""
	none := []domain.ControllerDevice{}
	if _, _, err := client.ControllerManagedSetups.Patch(ctx, "7", "fabric1", domain.ControllerManagedSetupPatch{Controllers: &none}); err == nil || body != "" {
		t.Fatalf("empty controllers err=%v, sent %q; want a refusal before any request", err, body)
	}
	if _, _, err := client.ControllerManagedSetups.PatchController(ctx, "7", "fabric1", "c", domain.ClassicDevicePatch{Clear: []string{"collectorId"}}); err == nil || body != "" {
		t.Fatalf("clearing collectorId err=%v, sent %q; want a refusal", err, body)
	}
}
