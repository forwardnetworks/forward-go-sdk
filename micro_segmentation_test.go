package forward

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
)

// These tests pin the wire shapes of MicroSegmentationSetupController (Forward 26.12, source f67e2575): the type=ILLUMIO query on
// every Illumio write, test and discovery, the action= query that tells three POSTs on one path apart, and no type on DELETE.

type msRequest struct {
	method, path, query string
	body                map[string]any
	rawBody             string
}

func recordMicroSeg(t *testing.T, reply string) (*Client, *[]msRequest) {
	t.Helper()
	var seen []msRequest
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s := msRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, rawBody: string(b)}
		_ = json.Unmarshal(b, &s.body)
		seen = append(seen, s)
		if reply == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = w.Write([]byte(reply))
	})
	return c, &seen
}

func TestMicroSegmentationCreateIllumioSendsForwardsShape(t *testing.T) {
	c, seen := recordMicroSeg(t, `{"name":"pce1","type":"ILLUMIO","pceUrl":"https://pce.example.com","illumioOrgId":"1","apiKeyId":"H-9","autoDetect":true,"collectorId":7,"discoveredWorkloadCount":0}`)
	out, _, err := c.MicroSegmentation.CreateIllumio(context.Background(), "net-1", domain.NewIllumioSetup{
		Name: "pce1", PceURL: "https://pce.example.com", IllumioOrgID: "1", APIKeyID: "H-9", CollectorID: "7",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := (*seen)[0]
	if got.method != http.MethodPost || !strings.HasSuffix(got.path, "/api/networks/net-1/micro-segmentation-setups") || got.query != "type=ILLUMIO" {
		t.Fatalf("sent %s %s?%s", got.method, got.path, got.query)
	}
	for k, want := range map[string]any{"name": "pce1", "pceUrl": "https://pce.example.com", "illumioOrgId": "1", "apiKeyId": "H-9", "collectorId": "7"} {
		if got.body[k] != want {
			t.Errorf("body.%s = %v, want %v", k, got.body[k], want)
		}
	}
	// Omitted optionals must stay omitted so Forward applies its own defaults (collect and autoDetect true).
	for _, absent := range []string{"collect", "autoDetect", "workloadHrefs", "proxyServerId"} {
		if _, present := got.body[absent]; present {
			t.Errorf("body carries %q although it was not set", absent)
		}
	}
	if out.Name != "pce1" || out.CollectorID != "7" || !out.AutoDetect || out.DiscoveredWorkloadCount != 0 {
		t.Fatalf("decoded %+v", out)
	}
}

func TestMicroSegmentationCreateIllumioRefusesWhatForwardRefuses(t *testing.T) {
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) { t.Fatal("no request expected") })
	good := domain.NewIllumioSetup{Name: "p", PceURL: "https://pce", IllumioOrgID: "1", APIKeyID: "H-1"}
	for name, mutate := range map[string]func(*domain.NewIllumioSetup){
		"no name":      func(n *domain.NewIllumioSetup) { n.Name = " " },
		"http url":     func(n *domain.NewIllumioSetup) { n.PceURL = "http://pce" },
		"no host":      func(n *domain.NewIllumioSetup) { n.PceURL = "https://" },
		"no scheme":    func(n *domain.NewIllumioSetup) { n.PceURL = "pce.example.com" },
		"blank org id": func(n *domain.NewIllumioSetup) { n.IllumioOrgID = "" },
		"no api key":   func(n *domain.NewIllumioSetup) { n.APIKeyID = "" },
	} {
		in := good
		mutate(&in)
		if _, _, err := c.MicroSegmentation.CreateIllumio(context.Background(), "net-1", in); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestMicroSegmentationUpdateSendsOnlyTheChangedFields(t *testing.T) {
	c, seen := recordMicroSeg(t, `{"name":"pce1","type":"ILLUMIO","autoDetect":false,"workloadHrefs":["w1"],"discoveredWorkloadCount":3}`)
	hrefs := []string{"w1"}
	out, _, err := c.MicroSegmentation.UpdateIllumio(context.Background(), "net-1", "pce1", domain.IllumioSetupPatch{
		AutoDetect: domain.Ptr(false), WorkloadHrefs: &hrefs,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := (*seen)[0]
	if got.method != http.MethodPatch || !strings.HasSuffix(got.path, "/micro-segmentation-setups/pce1") || got.query != "type=ILLUMIO" {
		t.Fatalf("sent %s %s?%s", got.method, got.path, got.query)
	}
	if len(got.body) != 2 || got.body["autoDetect"] != false {
		t.Fatalf("body %v, want only autoDetect and workloadHrefs", got.body)
	}
	if out.DiscoveredWorkloadCount != 3 || len(out.WorkloadHrefs) != 1 {
		t.Fatalf("decoded %+v", out)
	}
	for name, patch := range map[string]domain.IllumioSetupPatch{
		"empty":        {},
		"blank name":   {Name: domain.Ptr(" ")},
		"http pce url": {PceURL: domain.Ptr("http://pce")},
	} {
		if _, _, err := c.MicroSegmentation.UpdateIllumio(context.Background(), "net-1", "pce1", patch); err == nil {
			t.Errorf("%s patch: want error", name)
		}
	}
	if len(*seen) != 1 {
		t.Fatalf("a refused patch reached the wire: %d requests", len(*seen))
	}
}

func TestMicroSegmentationTestsAndDiscoveryTellThePostsApart(t *testing.T) {
	c, seen := recordMicroSeg(t, "")
	ctx := context.Background()
	if _, err := c.MicroSegmentation.TestIllumio(ctx, "net-1", domain.IllumioConnectivityTest{ID: "t1", PceURL: "https://pce", IllumioOrgID: "1", APIKeyID: "H-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MicroSegmentation.TestIllumioSetup(ctx, "net-1", "pce1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MicroSegmentation.TestIllumioSetup(ctx, "net-1", "pce1", &domain.IllumioSetupPatch{PceURL: domain.Ptr("https://other")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MicroSegmentation.CancelIllumioDiscovery(ctx, "net-1", "pce1"); err != nil {
		t.Fatal(err)
	}
	want := []struct{ method, suffix, query string }{
		{"POST", "/api/networks/net-1/micro-segmentation-setup-tests", "type=ILLUMIO"},
		{"POST", "/micro-segmentation-setups/pce1", "action=test&type=ILLUMIO"},
		{"POST", "/micro-segmentation-setups/pce1", "action=test&type=ILLUMIO"},
		{"POST", "/micro-segmentation-setups/pce1", "action=cancel-discovery&type=ILLUMIO"},
	}
	if len(*seen) != len(want) {
		t.Fatalf("%d requests, want %d", len(*seen), len(want))
	}
	for i, w := range want {
		g := (*seen)[i]
		if g.method != w.method || !strings.HasSuffix(g.path, w.suffix) || g.query != w.query {
			t.Errorf("request %d: %s %s?%s, want %s ...%s?%s", i, g.method, g.path, g.query, w.method, w.suffix, w.query)
		}
	}
	// The route consumes JSON: an unpatched test of a saved setup still sends an object, and a patch is sent as the patch.
	if (*seen)[1].rawBody != "{}" || (*seen)[2].body["pceUrl"] != "https://other" {
		t.Errorf("bodies %q and %v", (*seen)[1].rawBody, (*seen)[2].body)
	}
}

func TestMicroSegmentationDiscoverReturnsTheTaskID(t *testing.T) {
	c, seen := recordMicroSeg(t, `{"taskId":"T-42"}`)
	id, _, err := c.MicroSegmentation.DiscoverIllumio(context.Background(), "net-1", "pce1")
	if err != nil || id != "T-42" {
		t.Fatalf("id %q err %v", id, err)
	}
	if g := (*seen)[0]; g.method != "POST" || g.query != "action=discover&type=ILLUMIO" {
		t.Fatalf("sent %s ?%s", g.method, g.query)
	}
}

func TestMicroSegmentationReadsAndDelete(t *testing.T) {
	c, seen := recordMicroSeg(t, `{"state":"FAILED","startedAt":"2026-12-23T10:00:00Z","error":"boom","setups":[{"name":"a","type":"ILLUMIO","discoveredWorkloadCount":2}],"workloads":[{"href":"w1","name":"web","ipAddresses":["10.0.0.1"]}],"totalCount":9}`)
	ctx := context.Background()
	list, _, err := c.MicroSegmentation.List(ctx, "net-1")
	if err != nil || len(list) != 1 || list[0].DiscoveredWorkloadCount != 2 {
		t.Fatalf("list %+v err %v", list, err)
	}
	st, _, err := c.MicroSegmentation.DiscoveryStatus(ctx, "net-1", "a")
	if err != nil || st.State != domain.DiscoveryFailed || st.Error != "boom" || st.Active() {
		t.Fatalf("status %+v err %v", st, err)
	}
	// Nothing set sends no paging parameter, so Forward applies its own page size.
	if _, _, err := c.MicroSegmentation.DiscoveredWorkloads(ctx, "net-1", "a", "", nil, nil); err != nil {
		t.Fatal(err)
	}
	page, _, err := c.MicroSegmentation.DiscoveredWorkloads(ctx, "net-1", "a", "we b", domain.Ptr(10), domain.Ptr(5))
	if err != nil || page.TotalCount != 9 || page.Workloads[0].Href != "w1" {
		t.Fatalf("page %+v err %v", page, err)
	}
	if _, err := c.MicroSegmentation.Delete(ctx, "net-1", "a"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"GET /api/networks/net-1/micro-segmentation-setups ",
		"GET /api/networks/net-1/micro-segmentation-setups/a view=discovery",
		"GET /api/networks/net-1/micro-segmentation-setups/a/discovered-workloads ",
		"GET /api/networks/net-1/micro-segmentation-setups/a/discovered-workloads limit=5&offset=10&search=we+b",
		"DELETE /api/networks/net-1/micro-segmentation-setups/a ", // no type parameter on DELETE
	}
	for i, w := range want {
		if g := (*seen)[i]; g.method+" "+g.path+" "+g.query != w {
			t.Errorf("request %d: %s %s %s, want %s", i, g.method, g.path, g.query, w)
		}
	}
	if _, _, err := c.MicroSegmentation.DiscoveredWorkloads(ctx, "net-1", "a", "", domain.Ptr(-1), nil); err == nil {
		t.Error("a negative offset must be refused before any request")
	}
	if _, _, err := c.MicroSegmentation.Get(ctx, "net-1", "bad/name"); err == nil {
		t.Error("a setup name with a slash must be refused")
	}
}
