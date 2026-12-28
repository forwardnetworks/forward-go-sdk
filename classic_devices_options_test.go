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

func capturedBody(t *testing.T, respond string) (*httptest.Server, *[]byte) {
	t.Helper()
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		_, _ = io.WriteString(w, respond)
	}))
	t.Cleanup(server.Close)
	return server, &body
}

func decodeBody(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("body %q: %v", raw, err)
	}
	return out
}

// An enable password lives in a PRIVILEGED_MODE credential named by
// cliCredential2Id, so every write path must be able to carry it, and the
// per-device collection options must reach the wire only when stated, so an
// unset option leaves Forward's default (false is a different statement).
func TestClassicDeviceWritesCarryCredential2And3AndCollectionOptions(t *testing.T) {
	ctx := context.Background()
	server, body := capturedBody(t, `{"name":"sw1","host":"10.0.0.1"}`)
	client := newTestClient(t, server.URL)

	if _, _, err := client.ClassicDevices.Create(ctx, "net-1", domain.ClassicDeviceRequest{
		Name: "sw1", Host: "10.0.0.1", CLICredentialID: "L-1", CLICredential2ID: "PM-2", CLICredential3ID: "EM-3",
		CollectBGPAdvertisements: domain.Ptr(true), BGPTableType: "ADJ_RIB_IN", BGPPeerType: "EBGP", BGPAndBMPFailureHandling: "SWITCH_TO_CLI",
		DisableIPv6Collection: domain.Ptr(false), FullCollectionLog: domain.Ptr(true), EnableSNMPCollection: domain.Ptr(false),
	}); err != nil {
		t.Fatal(err)
	}
	got := decodeBody(t, *body)
	for key, want := range map[string]any{
		"cliCredential2Id": "PM-2", "cliCredential3Id": "EM-3", "collectBgpAdvertisements": true, "bgpTableType": "ADJ_RIB_IN",
		"bgpPeerType": "EBGP", "bgpAndBmpFailureHandling": "SWITCH_TO_CLI", "disableIpv6Collection": false,
		"fullCollectionLog": true, "enableSnmpCollection": false,
	} {
		if got[key] != want {
			t.Errorf("create %s = %v, want %v (body %s)", key, got[key], want, *body)
		}
	}
	if _, _, err := client.ClassicDevices.Create(ctx, "net-1", domain.ClassicDeviceRequest{Name: "sw2", Host: "10.0.0.2"}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"collectBgpAdvertisements", "bgpTableType", "disableIpv6Collection", "fullCollectionLog", "enableSnmpCollection", "cliCredential2Id"} {
		if _, sent := decodeBody(t, *body)[key]; sent {
			t.Errorf("an unset %s must not be sent: %s", key, *body)
		}
	}

	if _, err := client.ClassicDevices.PutBatch(ctx, "net-1", []domain.ClassicDeviceBatchItem{{
		Name: "sw1", Host: "10.0.0.1", CLICredentialID: "L-1", CLICredential2ID: "PM-2", CLICredential3ID: "EM-3",
		BGPAndBMPFailureHandling: "ALWAYS_USE_CLI", DisableIPv6Collection: domain.Ptr(true), FullCollectionLog: domain.Ptr(false),
	}}); err != nil {
		t.Fatal(err)
	}
	var items []map[string]any
	if err := json.Unmarshal(*body, &items); err != nil || len(items) != 1 {
		t.Fatalf("batch body %s: %v", *body, err)
	}
	for key, want := range map[string]any{
		"cliCredential2Id": "PM-2", "cliCredential3Id": "EM-3", "bgpAndBmpFailureHandling": "ALWAYS_USE_CLI",
		"disableIpv6Collection": true, "fullCollectionLog": false,
	} {
		if items[0][key] != want {
			t.Errorf("batch %s = %v, want %v (body %s)", key, items[0][key], want, *body)
		}
	}
}

// PATCH carries the new properties, and an explicit JSON null is the only way
// to clear one (Forward's JsonProp: absent = leave, null = clear), which a
// pointer cannot express. A property that is both set and cleared, or one that
// cannot be cleared, is refused before any request.
func TestClassicDevicePatchSetsAndClearsProperties(t *testing.T) {
	ctx := context.Background()
	server, body := capturedBody(t, `{"name":"sw1","host":"10.0.0.1"}`)
	client := newTestClient(t, server.URL)

	if _, _, err := client.ClassicDevices.Patch(ctx, "net-1", "sw1", domain.ClassicDevicePatch{
		CLICredential2ID: domain.Ptr("PM-2"), CollectBGPAdvertisements: domain.Ptr(false), BGPTableType: domain.Ptr("BOTH"),
		Clear: []string{"cliCredential3Id", "collectorId"},
	}); err != nil {
		t.Fatal(err)
	}
	got := decodeBody(t, *body)
	if got["cliCredential2Id"] != "PM-2" || got["collectBgpAdvertisements"] != false || got["bgpTableType"] != "BOTH" {
		t.Errorf("set properties missing: %s", *body)
	}
	for _, key := range []string{"cliCredential3Id", "collectorId"} {
		if value, sent := got[key]; !sent || value != nil {
			t.Errorf("%s must be an explicit null: %s", key, *body)
		}
	}
	if _, sent := got["note"]; sent {
		t.Errorf("an unmentioned property must be absent: %s", *body)
	}

	*body = nil
	for name, patch := range map[string]domain.ClassicDevicePatch{
		"set and cleared": {CLICredential2ID: domain.Ptr("PM-2"), Clear: []string{"cliCredential2Id"}},
		"not clearable":   {Clear: []string{"host"}},
	} {
		if _, _, err := client.ClassicDevices.Patch(ctx, "net-1", "sw1", patch); err == nil || len(*body) != 0 {
			t.Errorf("%s must fail before any request (err=%v, body=%q)", name, err, *body)
		}
	}
}

func TestClassicDeviceReadsCredential2And3AndCollectionOptions(t *testing.T) {
	var device domain.ClassicDevice
	if err := json.Unmarshal([]byte(`{"name":"sw1","host":"h","cliCredential2Id":"PM-2","cliCredential3Id":"EM-3","jumpServerId":"J-0","collectBgpAdvertisements":true,"bgpTableType":"ADJ_RIB_OUT","bgpPeerType":"IBGP","bgpAndBmpFailureHandling":"ALWAYS_USE_BMP","disableIpv6Collection":false,"fullCollectionLog":true}`), &device); err != nil {
		t.Fatal(err)
	}
	if device.CLICredential2ID != "PM-2" || device.CLICredential3ID != "EM-3" || device.JumpServerID != "J-0" ||
		device.CollectBGPAdvertisements == nil || !*device.CollectBGPAdvertisements || device.BGPTableType != "ADJ_RIB_OUT" ||
		device.BGPPeerType != "IBGP" || device.BGPAndBMPFailureHandling != "ALWAYS_USE_BMP" ||
		device.DisableIPv6Collection == nil || *device.DisableIPv6Collection || device.FullCollectionLog == nil || !*device.FullCollectionLog {
		t.Fatalf("device = %+v", device)
	}
	var bare domain.ClassicDevice
	if err := json.Unmarshal([]byte(`{"name":"sw2","host":"h"}`), &bare); err != nil || bare.DisableIPv6Collection != nil || bare.CollectBGPAdvertisements != nil {
		t.Fatalf("unstated options must stay nil: %+v, %v", bare, err)
	}
}

// TestClassicDevicePatchSendsNameOnlyWhenSet pins the rename property: absent when nil (a nil Name must not send
// "name":null, which Forward refuses with 400 "'name' is required"), and Clear refuses it.
func TestClassicDevicePatchSendsNameOnlyWhenSet(t *testing.T) {
	t.Parallel()
	if b, _ := json.Marshal(domain.ClassicDevicePatch{Name: domain.Ptr("edge-2")}); string(b) != `{"name":"edge-2"}` {
		t.Fatalf("patch with Name = %s", b)
	}
	if b, _ := json.Marshal(domain.ClassicDevicePatch{}); string(b) != `{}` {
		t.Fatalf("empty patch = %s", b)
	}
	if _, err := json.Marshal(domain.ClassicDevicePatch{Clear: []string{"name"}}); err == nil {
		t.Fatal("Clear: name was accepted; a device cannot be left unnamed")
	}
}

// TestClassicDevicePatchRenameWire pins a rename: the OLD name addresses the device, the new one travels in the body,
// the response carries the new name, and PatchMany refuses a Name before sending (Forward answers 500 to it).
func TestClassicDevicePatchRenameWire(t *testing.T) {
	t.Parallel()
	var method, uri, body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		method, uri, body = r.Method, r.RequestURI, string(b)
		_, _ = w.Write([]byte(`{"name":"edge-2","host":"10.0.0.2"}`))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	got, _, err := client.ClassicDevices.Patch(context.Background(), "net-1", "edge-1", domain.ClassicDevicePatch{Name: domain.Ptr("edge-2")})
	if err != nil || got.Name != "edge-2" {
		t.Fatalf("Patch = %#v, %v", got, err)
	}
	if method != http.MethodPatch || uri != "/api/networks/net-1/classic-devices/edge-1" || body != `{"name":"edge-2"}` {
		t.Fatalf("request = %s %s %s", method, uri, body)
	}
	uri = ""
	if _, err := client.ClassicDevices.PatchMany(context.Background(), "net-1", []string{"edge-1"}, domain.ClassicDevicePatch{Name: domain.Ptr("x")}); err == nil || uri != "" {
		t.Fatalf("PatchMany with Name: err=%v, sent %q; want a refusal before any request", err, uri)
	}
}

// TestClassicDevicePatchNewPropertiesAndClear pins the session, BMP, BGP-subnet and threshold properties added to ClassicDevicePatch: every property is sent under its spec name when set, absent when nil, and an explicit null through Clear.
func TestClassicDevicePatchNewPropertiesAndClear(t *testing.T) {
	t.Parallel()
	s, i32, i64, f, b := domain.Ptr("v"), domain.Ptr(int32(7)), domain.Ptr(int64(9)), domain.Ptr(float32(0.8)), domain.Ptr(true)
	subnets := []string{"10.0.0.0/8"}
	patch := domain.ClassicDevicePatch{
		PaginationMode: s, TerminalWidth: i32, LargeRTT: b, MinBytesReadPerSec: i64, MaxConnectionsPerMin: i32,
		UseFileTransferForLargeOutput: b, Prompt: s, PromptResponse: s, BMPStationHost: s, BGPSubnetsToCollect: &subnets,
		HighCPUUsage: f, HighMemoryUsage: f, HighInputUtilization: f, HighOutputUtilization: f,
		MediumCPUUsage: f, MediumMemoryUsage: f, MediumInputUtilization: f, MediumOutputUtilization: f,
	}
	raw, err := json.Marshal(patch)
	if err != nil {
		t.Fatal(err)
	}
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sent); err != nil {
		t.Fatal(err)
	}
	names := strings.Fields("paginationMode terminalWidth largeRtt minBytesReadPerSec maxConnectionsPerMin useFileTransferForLargeOutput prompt promptResponse bmpStationHost bgpSubnetsToCollect highCpuUsage highMemoryUsage highInputUtilization highOutputUtilization mediumCpuUsage mediumMemoryUsage mediumInputUtilization mediumOutputUtilization")
	if len(sent) != len(names) {
		t.Fatalf("sent %d properties %s, want %d", len(sent), raw, len(names))
	}
	if string(sent["highCpuUsage"]) != "0.8" || string(sent["bgpSubnetsToCollect"]) != `["10.0.0.0/8"]` {
		t.Fatalf("float or list encoding wrong: %s", raw)
	}
	for _, name := range names {
		if _, ok := sent[name]; !ok {
			t.Errorf("%s not sent", name)
		}
		out, err := json.Marshal(domain.ClassicDevicePatch{Clear: []string{name}})
		if err != nil || string(out) != `{"`+name+`":null}` {
			t.Errorf("Clear %s = %s, %v; want an explicit null", name, out, err)
		}
	}
	empty := []string{}
	if out, _ := json.Marshal(domain.ClassicDevicePatch{BGPSubnetsToCollect: &empty}); string(out) != `{"bgpSubnetsToCollect":[]}` {
		t.Fatalf("empty subnet list = %s, want [] kept distinct from absent", out)
	}
}

// TestClassicDevicePatchClearsEveryClearableProperty fails when a ClassicDevicePatch property is added without deciding
// whether it can be cleared: every property Forward accepts null for is listed here, and name and host are not.
func TestClassicDevicePatchClearsEveryClearableProperty(t *testing.T) {
	t.Parallel()
	for _, name := range strings.Fields("type port collect note collectorId cliCredentialId cliCredential2Id cliCredential3Id httpCredentialId snmpCredentialId jumpServerId enableSnmpCollection collectBgpAdvertisements bgpTableType bgpPeerType bgpAndBmpFailureHandling disableIpv6Collection fullCollectionLog paginationMode terminalWidth largeRtt minBytesReadPerSec maxConnectionsPerMin useFileTransferForLargeOutput prompt promptResponse bmpStationHost bgpSubnetsToCollect highCpuUsage highMemoryUsage highInputUtilization highOutputUtilization mediumCpuUsage mediumMemoryUsage mediumInputUtilization mediumOutputUtilization") {
		if out, err := json.Marshal(domain.ClassicDevicePatch{Clear: []string{name}}); err != nil || string(out) != `{"`+name+`":null}` {
			t.Errorf("Clear %s = %s, %v; want an explicit null", name, out, err)
		}
	}
	for _, name := range []string{"name", "host"} {
		if _, err := json.Marshal(domain.ClassicDevicePatch{Clear: []string{name}}); err == nil {
			t.Errorf("Clear %s was accepted; Forward answers 400 to a null %s", name, name)
		}
	}
}

// putBatch builds the stored device from the item alone, so a BMP station left out of the item is erased: it has to be a field of the
// batch item (and of the single-device request) rather than a follow-up PATCH. Unset must send nothing so Forward's default applies.
func TestClassicDeviceBMPStationHostOnBatchAndCreate(t *testing.T) {
	var bodies []string
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, r.URL.RawQuery+" "+string(b))
		_, _ = w.Write([]byte(`{"name":"r1","host":"10.0.0.1","bmpStationHost":"10.9.9.9"}`))
	})
	ctx := context.Background()
	if _, err := c.ClassicDevices.PutBatch(ctx, "n1", []domain.ClassicDeviceBatchItem{{Name: "r1", Host: "10.0.0.1", BMPStationHost: "10.9.9.9"}, {Name: "r2", Host: "10.0.0.2"}}); err != nil {
		t.Fatal(err)
	}
	dev, _, err := c.ClassicDevices.Create(ctx, "n1", domain.ClassicDeviceRequest{Name: "r1", Host: "10.0.0.1", BMPStationHost: "10.9.9.9"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(bodies[0], "action=putBatch ") {
		t.Fatalf("first request is not the batch: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], `"bmpStationHost":"10.9.9.9"`) || strings.Count(bodies[0], "bmpStationHost") != 1 {
		t.Fatalf("batch: only the item that sets it may send it: %s", bodies[0])
	}
	if !strings.Contains(bodies[1], `"bmpStationHost":"10.9.9.9"`) {
		t.Fatalf("create: %s", bodies[1])
	}
	if dev == nil || dev.BMPStationHost != "10.9.9.9" {
		t.Fatalf("a read must carry the station: %+v", dev)
	}
}
