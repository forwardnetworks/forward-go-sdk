package forward

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// These tests pin the wire shapes of DnsSettingsController (Forward source 72043a020107): the {"groups": [...]} envelope, the
// ?with=transferResults and action= queries that tell routes on one path apart, the omitted optionals, the two transfer result
// shapes, the typed in-progress refusal, and that a TSIG key reaches the wire but never a log line, error or String.

type dnsRequest struct {
	method, path, query string
	body                map[string]any
}

func recordDNS(t *testing.T, status int, reply string) (*Client, *[]dnsRequest) {
	t.Helper()
	var seen []dnsRequest
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s := dnsRequest{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		_ = json.Unmarshal(b, &s.body)
		seen = append(seen, s)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	})
	return c, &seen
}

func TestDNSTSIGKeyIsSentButNeverPrinted(t *testing.T) {
	const secret = "c2VjcmV0LWtleS1ieXRlcw=="
	c, seen := recordDNS(t, http.StatusCreated, `{"id":"TS-1","name":"zone-key","algorithm":"HMAC_SHA256","keyName":"k.example.","key":"SECRET-7","createdAt":"2026-12-24T00:00:00Z"}`)
	in := domain.NewTSIGCredential{Name: "zone-key", Algorithm: domain.TSIGHmacSHA256, KeyName: "k.example.", Key: secret}
	out, _, err := c.DNS.CreateTSIGCredential(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	got := (*seen)[0]
	if got.method != http.MethodPost || got.path != "/api/tsig-credentials" {
		t.Fatalf("sent %s %s", got.method, got.path)
	}
	if got.body["key"] != secret || got.body["algorithm"] != "HMAC_SHA256" || got.body["keyName"] != "k.example." {
		t.Errorf("body = %v: the key must reach Forward", got.body)
	}
	if out.ID != "TS-1" || out.KeyRef != "SECRET-7" || len(out.Attribution) == 0 {
		t.Errorf("credential = %+v", out)
	}
	for _, text := range []string{fmt.Sprint(in), fmt.Sprintf("%v %+v %#v %s %q", in, in, in, in.Key, in.Key), in.Key.String()} {
		if strings.Contains(text, secret) {
			t.Errorf("a printed form carries the key: %s", text)
		}
	}
	if in.Key.Reveal() != secret {
		t.Error("Reveal must return the key for a caller that passes it on")
	}
}

func TestDNSRefusesBadInputBeforeAnyRequest(t *testing.T) {
	c, seen := recordDNS(t, http.StatusOK, `{}`)
	ctx := context.Background()
	if _, _, err := c.DNS.CreateTSIGCredential(ctx, domain.NewTSIGCredential{Name: "n", Algorithm: "MD2", KeyName: "k", Key: "a2V5"}); err == nil {
		t.Error("an unknown algorithm must be refused")
	}
	if _, _, err := c.DNS.CreateGroup(ctx, domain.NewDNSGroup{Name: "g", Zones: []string{"a.com", "A.com"}, CollectorID: "1", Servers: []domain.DNSServer{{IP: "1.1.1.1"}}}); err == nil {
		t.Error("a duplicate zone must be refused")
	}
	if _, _, err := c.DNS.CreateGroup(ctx, domain.NewDNSGroup{Name: "g", Zones: []string{"a.com"}, CollectorID: "1", Servers: []domain.DNSServer{{IP: "1.1.1.1"}, {IP: "1.1.1.1"}}}); err == nil {
		t.Error("a duplicate server ip must be refused")
	}
	if _, err := c.DNS.UpdateGroup(ctx, "g", domain.DNSGroupPatch{}); err == nil {
		t.Error("an empty patch must be refused")
	}
	if _, err := c.DNS.TransferZone(ctx, "g", " "); err == nil {
		t.Error("an empty zone must be refused")
	}
	if _, err := c.DNS.DeleteGroup(ctx, " "); err == nil {
		t.Error("an empty group name must be refused")
	}
	if len(*seen) != 0 {
		t.Fatalf("sent %d requests for invalid input, want none", len(*seen))
	}
}

func TestDNSGroupsReadThroughTheEnvelopeAndKeepTheStoredFields(t *testing.T) {
	c, seen := recordDNS(t, http.StatusOK, `{"groups":[{"name":"corp","zones":["example.com","example.org"],"collectorId":"7","servers":[{"ip":"192.0.2.1","credentialId":"TS-1"},{"ip":"192.0.2.2"}],"enabled":true,"createdAt":"2026-12-24T00:00:00Z","createdBy":"u1"}]}`)
	groups, _, err := c.DNS.ListGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q := (*seen)[0]; q.method != http.MethodGet || q.path != "/api/integrations/dns/groups" || q.query != "" {
		t.Fatalf("sent %v", q)
	}
	g := groups[0]
	if g.Name != "corp" || len(g.Zones) != 2 || g.CollectorID != "7" || !g.Enabled || g.Servers[0].CredentialID != "TS-1" || g.Servers[1].CredentialID != "" {
		t.Errorf("group = %+v", g)
	}
	if !strings.Contains(string(g.Attribution), "createdBy") {
		t.Errorf("attribution = %s", g.Attribution)
	}
}

func TestDNSGroupsWithResultsDecodeBothResultShapes(t *testing.T) {
	c, seen := recordDNS(t, http.StatusOK, `{"groups":[{"name":"corp","zones":["a.com","b.com"],"collectorId":"7","servers":[{"ip":"192.0.2.1"}],"enabled":true,"transferResults":[
	 {"status":"SUCCESS","zone":"a.com","dnsServerIp":"192.0.2.1","numTransferredRecords":12,"minTtlSeconds":300,"transferredAt":"2026-12-24T01:00:00Z","clientPackageVersion":"26.12.0"},
	 {"zone":"b.com","attemptedServers":[{"ip":"192.0.2.1","errorMsg":"refused","at":"2026-12-24T01:01:00Z"}],"clientPackageVersion":"26.12.0"}]}]}`)
	groups, _, err := c.DNS.ListGroupsWithResults(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q := (*seen)[0]; q.query != "with=transferResults" {
		t.Fatalf("query = %q", q.query)
	}
	res := groups[0].TransferResults
	if len(res) != 2 || groups[0].Name != "corp" {
		t.Fatalf("group = %+v", groups[0])
	}
	if !res[0].Succeeded() || res[0].NumTransferredRecords != 12 || res[0].MinTTLSeconds != 300 || res[0].DNSServerIP != "192.0.2.1" {
		t.Errorf("success = %+v", res[0])
	}
	// A failure that states no status is read as a failure from its attemptedServers.
	if res[1].Succeeded() || res[1].Status != domain.ZoneTransferFailure || len(res[1].AttemptedServers) != 1 || res[1].AttemptedServers[0].ErrorMsg != "refused" {
		t.Errorf("failure = %+v", res[1])
	}
}

func TestDNSTransferZoneSendsTheActionAndMatchesInProgress(t *testing.T) {
	c, seen := recordDNS(t, http.StatusOK, ``)
	if _, err := c.DNS.TransferZone(context.Background(), "corp group", "example.com"); err != nil {
		t.Fatal(err)
	}
	q := (*seen)[0]
	if q.method != http.MethodPost || q.path != "/api/integrations/dns/groups/corp%20group" && q.path != "/api/integrations/dns/groups/corp group" || q.query != "action=transfer&zone=example.com" {
		t.Fatalf("sent %v", q)
	}

	busy, _ := recordDNS(t, http.StatusBadRequest, `{"message":"Zone transfer for 'example.com' is already in progress"}`)
	_, err := busy.DNS.TransferZone(context.Background(), "corp", "example.com")
	if !errors.Is(err, ports.ErrZoneTransferInProgress) || !domain.IsZoneTransferInProgress(err) || !ports.IsErrorKind(err, ports.ErrorKindZoneTransferInProgress) {
		t.Fatalf("an in-progress refusal must be typed, got %v", err)
	}

	// Another 400 on the same route is not an in-progress refusal.
	other, _ := recordDNS(t, http.StatusBadRequest, `{"message":"Group name 'x' not found"}`)
	_, err = other.DNS.TransferZone(context.Background(), "corp", "example.com")
	if err == nil || errors.Is(err, ports.ErrZoneTransferInProgress) {
		t.Fatalf("a different 400 must not match ErrZoneTransferInProgress: %v", err)
	}
}

func TestDNSUpdateGroupSendsOnlyTheNamedFieldsAndSwitchUsesActions(t *testing.T) {
	c, seen := recordDNS(t, http.StatusNoContent, ``)
	ctx := context.Background()
	if _, err := c.DNS.UpdateGroup(ctx, "corp", domain.DNSGroupPatch{Enabled: domain.Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if b := (*seen)[0].body; len(b) != 1 || b["enabled"] != false {
		t.Errorf("patch body = %v, want only enabled=false (nil fields must stay unsent)", b)
	}
	if _, err := c.DNS.Enable(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DNS.Disable(ctx); err != nil {
		t.Fatal(err)
	}
	if q := (*seen)[1]; q.method != http.MethodPost || q.path != "/api/integrations/dns" || q.query != "action=enable" {
		t.Errorf("enable sent %v", q)
	}
	if q := (*seen)[2]; q.query != "action=disable" {
		t.Errorf("disable sent %v", q)
	}
	cfg, _ := recordDNS(t, http.StatusOK, `{"enabled":true,"numGroups":3,"numEnabledGroups":2}`)
	got, _, err := cfg.DNS.Configuration(ctx)
	if err != nil || !got.Enabled || got.NumGroups != 3 || got.NumEnabledGroups != 2 {
		t.Fatalf("configuration = %+v, %v", got, err)
	}
}

// A write is resent after a 502 only when its method is idempotent (RetryPolicy): a DELETE is, a POST or PATCH could have been
// applied already, so it is sent once. The DNS writes follow the standing rules, which no sealed test covers for this family.
func TestDNSWritesFollowTheStandingRetryRules(t *testing.T) {
	for _, tc := range []struct {
		name  string
		send  func(c *Client) error
		sends int
	}{
		{"DELETE group", func(c *Client) error { _, err := c.DNS.DeleteGroup(context.Background(), "corp"); return err }, 2},
		{"PATCH group", func(c *Client) error {
			_, err := c.DNS.UpdateGroup(context.Background(), "corp", domain.DNSGroupPatch{Enabled: domain.Ptr(true)})
			return err
		}, 1},
		{"POST transfer", func(c *Client) error {
			_, err := c.DNS.TransferZone(context.Background(), "corp", "example.com")
			return err
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var n int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n++
				if n == 1 {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()
			policy := DefaultRetryPolicy()
			policy.Delay, policy.MaxDelay = time.Millisecond, time.Millisecond
			c, err := NewClient(Config{HTTPClient: privateHTTPClient(), BaseURL: server.URL, Username: "u", Password: "p", Retry: policy})
			if err != nil {
				t.Fatal(err)
			}
			_ = tc.send(c)
			if n != tc.sends {
				t.Errorf("the server saw %d requests after a 502, want %d", n, tc.sends)
			}
		})
	}
}
