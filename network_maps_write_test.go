package forward

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The writes of NetworkMaps, checked against what Forward's NetworkMapController and its patch records take (read at the three pins; no
// live Forward). The server records method, raw request URI and body, and answers as the controller does: 201 with the summary or the
// rule on a create, 204 without a body on the rest.

type mapWrite struct{ method, uri, body string }

type mapWriteLog struct {
	mu   sync.Mutex
	list []mapWrite
}

func (l *mapWriteLog) all() []mapWrite {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]mapWrite(nil), l.list...)
}

func mapWriteServer(t *testing.T) (*httptest.Server, *mapWriteLog) {
	t.Helper()
	log := &mapWriteLog{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		log.mu.Lock()
		log.list = append(log.list, mapWrite{r.Method, r.URL.RequestURI(), string(body)})
		log.mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/networks/7/maps":
			if strings.Contains(string(body), `"name":"Taken"`) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"message":"A map named 'Taken' already exists"}`)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"41","name":"New","pinned":false,"createdBy":"mary"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/networks/7/maps/gone":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"message":"Map gone not found"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/networks/7/maps/3/link-appearance-rules":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":2,"disabled":false,"selector":{"type":"PHYSICAL","linkType":"IPSEC"},"strokeColor":"#ff0000","strokeStyle":"DASHED","strokeWidth":3}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/networks/7/maps/3/link-appearance-rules":
			_, _ = io.WriteString(w, `{"linkAppearanceRules":[{"id":"1","selector":{"type":"BGP","peeringType":"EXTERNAL"},"strokeWidth":2},{"id":2,"selector":{"type":"PHYSICAL","linkSpeedMbps":10000},"strokeColor":"#00ff00"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/networks/7/maps/3/link-appearance-rules/2":
			_, _ = io.WriteString(w, `{"id":2,"selector":{"type":"PHYSICAL","linkSpeedMbps":10000},"strokeColor":"#00ff00"}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)
	return server, log
}

// Create sends the name, devices and defaults and reads back only the summary row; the directory travels as a query parameter and an
// empty directory sends none, so Forward puts the map in the root. A taken name is Forward's 400, not a second map.
func TestNetworkMapsCreate(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	x := 10.5
	info, _, err := maps.Create(ctx, "7", "/prod/core", domain.NewNetworkMap{
		Name: "New", Pinned: domain.Ptr(false),
		Devices:        []domain.NetworkMapDevice{{Name: "core-1", X: &x}},
		DeviceDefaults: []byte(`{"showName":true}`),
	})
	if err != nil || info.ID != "41" || info.Name != "New" || info.CreatedBy != "mary" {
		t.Fatalf("Create = %+v, %v", info, err)
	}
	if _, _, err := maps.Create(ctx, "7", "", domain.NewNetworkMap{Name: "Plain"}); err != nil {
		t.Fatal(err)
	}
	_, resp, err := maps.Create(ctx, "7", "", domain.NewNetworkMap{Name: "Taken"})
	if !ports.IsStatus(err, http.StatusBadRequest) || resp == nil {
		t.Fatalf("a taken name must be Forward's 400, got %v", err)
	}
	got := log.all()
	if got[0].method != "POST" || got[0].uri != "/api/networks/7/maps?directory=%2Fprod%2Fcore" ||
		got[0].body != `{"name":"New","pinned":false,"devices":[{"name":"core-1","x":10.5}],"deviceDefaults":{"showName":true}}` {
		t.Fatalf("create request = %+v", got[0])
	}
	if got[1].uri != "/api/networks/7/maps" || got[1].body != `{"name":"Plain"}` {
		t.Fatalf("a create without a directory must send no parameter: %+v", got[1])
	}

	before := len(log.all())
	for _, bad := range []struct {
		directory string
		body      domain.NewNetworkMap
	}{{"", domain.NewNetworkMap{Name: "  "}}, {"prod", domain.NewNetworkMap{Name: "x"}}, {"/prod/", domain.NewNetworkMap{Name: "x"}}} {
		if _, _, err := maps.Create(ctx, "7", bad.directory, bad.body); err == nil {
			t.Fatalf("Create(%q, %+v) must be refused", bad.directory, bad.body)
		}
	}
	if len(log.all()) != before {
		t.Fatal("a refused create must send nothing")
	}
}

// An absent patch field is left out of the body so Forward leaves it unchanged; a false or zero the caller set is still sent, and a patch
// that sets nothing is refused before any request.
func TestNetworkMapsUpdateSendsOnlyWhatIsSet(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	name := "Renamed"
	if _, err := maps.Update(ctx, "7", "3", domain.NetworkMapPatch{Name: &name, Pinned: domain.Ptr(false), DeviceSettingsToRemove: []string{"core-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.Update(ctx, "7", "3", domain.NetworkMapPatch{}); err == nil {
		t.Fatal("an empty patch must be refused")
	}
	blank := " "
	if _, err := maps.Update(ctx, "7", "3", domain.NetworkMapPatch{Name: &blank}); err == nil {
		t.Fatal("a blank name must be refused")
	}
	if _, err := maps.Update(ctx, "7", " ", domain.NetworkMapPatch{Pinned: domain.Ptr(true)}); err == nil {
		t.Fatal("a missing map id must be refused")
	}
	got := log.all()
	if len(got) != 1 || got[0].method != "PATCH" || got[0].uri != "/api/networks/7/maps/3" ||
		got[0].body != `{"name":"Renamed","pinned":false,"deviceSettingsToRemove":["core-1"]}` {
		t.Fatalf("requests = %+v", got)
	}
}

// Delete answers nothing; a map already gone is Forward's 404, which the caller reads with IsGone, so the SDK does not hide a delete that
// found nothing.
func TestNetworkMapsDelete(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	if _, err := maps.Delete(ctx, "7", "3"); err != nil {
		t.Fatal(err)
	}
	_, err := maps.Delete(ctx, "7", "gone")
	if !ports.IsGone(err) {
		t.Fatalf("a map already gone must read as IsGone, got %v", err)
	}
	if _, err := maps.Delete(ctx, "7", ""); err == nil {
		t.Fatal("an empty map id must never become the collection route")
	}
	got := log.all()
	if len(got) != 2 || got[0].method != "DELETE" || got[0].uri != "/api/networks/7/maps/3" {
		t.Fatalf("requests = %+v", got)
	}
}

// The three snapshot-scoped patches send the snapshot only when named (Forward then takes the latest processed one), refuse what Forward
// refuses from the body alone, and keep the "<device> <port>" form of an interface name.
func TestNetworkMapsSnapshotScopedEdits(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	if _, err := maps.EditDevices(ctx, "7", "3", "s9", domain.NetworkMapDevicePatch{DevicesToAdd: []domain.NetworkMapDevice{{Name: "edge-1"}}, DevicesToRemove: []string{"core-9"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.EditDevices(ctx, "7", "3", "", domain.NetworkMapDevicePatch{DevicesToRemove: []string{"core-9"}}); err != nil {
		t.Fatal(err)
	}
	x, y := 1.0, 2.0
	hidden := true
	if _, err := maps.EditInterfaceSettings(ctx, "7", "3", "s9", domain.NetworkMapInterfaceSettingsPatch{
		SettingsToUpdate: []domain.NetworkMapInterfaceSetting{{Name: "core-1 Ethernet1/1", X: &x, Y: &y, Hidden: &hidden}},
		SettingsToRemove: []string{"core-1 Ethernet1/2"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.EditHiddenLinks(ctx, "7", "3", "s9", domain.NetworkMapHiddenLinksPatch{
		HiddenLinksToAdd: []domain.NetworkMapLink{{Port1: "core-1 Ethernet1/1", Port2: "edge-1 Ethernet2"}},
	}); err != nil {
		t.Fatal(err)
	}
	want := []mapWrite{
		{"PATCH", "/api/networks/7/maps/3/devices?snapshotId=s9", `{"devicesToAdd":[{"name":"edge-1"}],"devicesToRemove":["core-9"]}`},
		{"PATCH", "/api/networks/7/maps/3/devices", `{"devicesToRemove":["core-9"]}`},
		{"PATCH", "/api/networks/7/maps/3/interface-settings?snapshotId=s9", `{"settingsToUpdate":[{"name":"core-1 Ethernet1/1","x":1,"y":2,"hidden":true}],"settingsToRemove":["core-1 Ethernet1/2"]}`},
		{"PATCH", "/api/networks/7/maps/3/hidden-links?snapshotId=s9", `{"hiddenLinksToAdd":[{"port1":"core-1 Ethernet1/1","port2":"edge-1 Ethernet2"}]}`},
	}
	got := log.all()
	if len(got) != len(want) {
		t.Fatalf("requests = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	refused := []error{
		callErr(maps.EditDevices(ctx, "7", "3", "", domain.NetworkMapDevicePatch{})),
		callErr(maps.EditDevices(ctx, "7", "3", "", domain.NetworkMapDevicePatch{DevicesToAdd: []domain.NetworkMapDevice{{Name: "Core-1"}}, DevicesToRemove: []string{"core-1"}})),
		callErr(maps.EditInterfaceSettings(ctx, "7", "3", "", domain.NetworkMapInterfaceSettingsPatch{SettingsToUpdate: []domain.NetworkMapInterfaceSetting{{Name: "core-1"}}})),
		callErr(maps.EditInterfaceSettings(ctx, "7", "3", "", domain.NetworkMapInterfaceSettingsPatch{SettingsToUpdate: []domain.NetworkMapInterfaceSetting{{Name: "core-1 e1", X: &x}}})),
		callErr(maps.EditInterfaceSettings(ctx, "7", "3", "", domain.NetworkMapInterfaceSettingsPatch{SettingsToUpdate: []domain.NetworkMapInterfaceSetting{{Name: "core-1 e1"}, {Name: "CORE-1 E1"}}})),
		callErr(maps.EditHiddenLinks(ctx, "7", "3", "", domain.NetworkMapHiddenLinksPatch{
			HiddenLinksToAdd:    []domain.NetworkMapLink{{Port1: "a x", Port2: "b y"}},
			HiddenLinksToRemove: []domain.NetworkMapLink{{Port1: "B y", Port2: "a x"}},
		})),
	}
	for i, err := range refused {
		if err == nil {
			t.Errorf("refusal %d: want an error", i)
		}
	}
	if len(log.all()) != len(want) {
		t.Fatal("a refused patch must send nothing")
	}
}

func callErr(_ *ports.Response, err error) error { return err }

// Link appearance rules: the id arrives as a number or a string, the list is an envelope, the create answers with the rule and its new id,
// and a patch sends a zero position (move to the front) but leaves out what is nil. A rule Forward would refuse never leaves the client.
func TestNetworkMapsLinkAppearanceRules(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	rules, _, err := maps.LinkAppearanceRules(ctx, "7", "3")
	if err != nil || len(rules) != 2 || rules[0].ID != "1" || rules[0].Selector.Type != domain.LinkSelectorBGP || rules[0].Selector.PeeringType != "EXTERNAL" ||
		rules[1].ID != "2" || *rules[1].Selector.LinkSpeedMbps != 10000 || rules[1].StrokeColor != "#00ff00" {
		t.Fatalf("LinkAppearanceRules = %+v, %v", rules, err)
	}
	one, _, err := maps.LinkAppearanceRule(ctx, "7", "3", "2")
	if err != nil || one.ID != "2" || one.StrokeColor != "#00ff00" {
		t.Fatalf("LinkAppearanceRule = %+v, %v", one, err)
	}
	width := 3
	added, _, err := maps.AddLinkAppearanceRule(ctx, "7", "3", domain.LinkAppearanceRuleDef{
		Selector:    domain.LinkAppearanceSelector{Type: domain.LinkSelectorPhysical, LinkType: domain.LinkTypeIPsec},
		StrokeColor: "#ff0000", StrokeStyle: domain.StrokeDashed, StrokeWidth: &width,
	})
	if err != nil || added.ID != "2" || added.Selector.LinkType != "IPSEC" || added.StrokeStyle != "DASHED" || *added.StrokeWidth != 3 {
		t.Fatalf("AddLinkAppearanceRule = %+v, %v", added, err)
	}
	if _, err := maps.EditLinkAppearanceRule(ctx, "7", "3", "2", domain.LinkAppearanceRulePatch{Position: domain.Ptr(0), Disabled: domain.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.DeleteLinkAppearanceRule(ctx, "7", "3", "2"); err != nil {
		t.Fatal(err)
	}
	want := []mapWrite{
		{"GET", "/api/networks/7/maps/3/link-appearance-rules", ""},
		{"GET", "/api/networks/7/maps/3/link-appearance-rules/2", ""},
		{"POST", "/api/networks/7/maps/3/link-appearance-rules", `{"selector":{"type":"PHYSICAL","linkType":"IPSEC"},"strokeColor":"#ff0000","strokeStyle":"DASHED","strokeWidth":3}`},
		{"PATCH", "/api/networks/7/maps/3/link-appearance-rules/2", `{"disabled":false,"position":0}`},
		{"DELETE", "/api/networks/7/maps/3/link-appearance-rules/2", ""},
	}
	got := log.all()
	if len(got) != len(want) {
		t.Fatalf("requests = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	w8, w0 := 8, 0
	badSpeed := 1234
	bgp := domain.LinkAppearanceSelector{Type: domain.LinkSelectorBGP, PeeringType: domain.BGPPeeringInternal}
	for name, def := range map[string]domain.LinkAppearanceRuleDef{
		"no style":           {Selector: bgp},
		"width over 7":       {Selector: bgp, StrokeWidth: &w8},
		"width under 1":      {Selector: bgp, StrokeWidth: &w0},
		"colour without #":   {Selector: bgp, StrokeColor: "ff0000"},
		"short colour":       {Selector: bgp, StrokeColor: "#fff"},
		"unknown style":      {Selector: bgp, StrokeStyle: "WAVY"},
		"physical empty":     {Selector: domain.LinkAppearanceSelector{Type: domain.LinkSelectorPhysical}, StrokeStyle: "SOLID"},
		"physical bad speed": {Selector: domain.LinkAppearanceSelector{Type: domain.LinkSelectorPhysical, LinkSpeedMbps: &badSpeed}, StrokeStyle: "SOLID"},
		"bgp unknown link":   {Selector: domain.LinkAppearanceSelector{Type: domain.LinkSelectorBGP, PeeringType: "UNKNOWN_LINK"}, StrokeStyle: "SOLID"},
		"bgp with linkType":  {Selector: domain.LinkAppearanceSelector{Type: domain.LinkSelectorBGP, PeeringType: "INTERNAL", LinkType: "GRE"}, StrokeStyle: "SOLID"},
		"no selector type":   {Selector: domain.LinkAppearanceSelector{LinkType: "GRE"}, StrokeStyle: "SOLID"},
	} {
		if _, _, err := maps.AddLinkAppearanceRule(ctx, "7", "3", def); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}
	minus := -1
	for name, patch := range map[string]domain.LinkAppearanceRulePatch{
		"empty":             {},
		"negative position": {Position: &minus},
		"bad colour":        {StrokeColor: ptrString("red")},
	} {
		if _, err := maps.EditLinkAppearanceRule(ctx, "7", "3", "2", patch); err == nil {
			t.Errorf("patch %s: must be refused", name)
		}
	}
	if _, err := maps.DeleteLinkAppearanceRule(ctx, "7", "3", ""); err == nil {
		t.Error("an empty rule id must never become the collection route")
	}
	if len(log.all()) != len(want) {
		t.Fatal("a refused rule must send nothing")
	}
}

func ptrString(s string) *string { return &s }

// A directory is ONE path segment, so its slashes travel as %2F (as Forward's own tests send them), a delete says deleteMaps only when
// asked, and the root is refused before any request.
func TestNetworkMapsDirectories(t *testing.T) {
	t.Parallel()
	server, log := mapWriteServer(t)
	maps := newTestClient(t, server.URL).NetworkMaps
	ctx := context.Background()

	if _, err := maps.CreateDirectory(ctx, "7", "/prod/core"); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.EditDirectory(ctx, "7", "/prod", domain.NetworkMapDirectoryPatch{Path: "/live", MapIDsToMove: []domain.Identifier{"3", "4"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.DeleteDirectory(ctx, "7", "/live", false); err != nil {
		t.Fatal(err)
	}
	if _, err := maps.DeleteDirectory(ctx, "7", "/live/old", true); err != nil {
		t.Fatal(err)
	}
	want := []mapWrite{
		{"PUT", "/api/networks/7/map-directories/%2Fprod%2Fcore", ""},
		{"PATCH", "/api/networks/7/map-directories/%2Fprod", `{"path":"/live","mapIdsToMove":["3","4"]}`},
		{"DELETE", "/api/networks/7/map-directories/%2Flive", ""},
		{"DELETE", "/api/networks/7/map-directories/%2Flive%2Fold?deleteMaps=true", ""},
	}
	got := log.all()
	if len(got) != len(want) {
		t.Fatalf("requests = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request %d = %+v, want %+v", i, got[i], want[i])
		}
	}

	refused := []error{
		callErr(maps.CreateDirectory(ctx, "7", "/")),
		callErr(maps.CreateDirectory(ctx, "7", "prod")),
		callErr(maps.CreateDirectory(ctx, "7", "/prod/")),
		callErr(maps.CreateDirectory(ctx, "7", "/a//b")),
		callErr(maps.DeleteDirectory(ctx, "7", "/", true)),
		callErr(maps.EditDirectory(ctx, "7", "/prod", domain.NetworkMapDirectoryPatch{})),
		callErr(maps.EditDirectory(ctx, "7", "/prod", domain.NetworkMapDirectoryPatch{Path: "/"})),
		callErr(maps.EditDirectory(ctx, "7", "/prod", domain.NetworkMapDirectoryPatch{Path: "live"})),
	}
	for i, err := range refused {
		if err == nil {
			t.Errorf("refusal %d: want an error", i)
		}
	}
	if len(log.all()) != len(want) {
		t.Fatal("a refused directory call must send nothing")
	}
}
