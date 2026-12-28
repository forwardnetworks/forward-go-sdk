package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// Forward can fail a streamed bulk search after it has started the response, and the body may then end cleanly between two
// records. A stream with fewer results than queries must be an error, or a caller takes a cut-short answer for the whole one.
// The results that did arrive are still delivered, and the request is not sent again.
func TestPathsBulkSeqRefusesACutShortStream(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json-seq")
		_, _ = w.Write([]byte("\x1e{}\n"))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	queries := []ports.PathQuery{{DstIP: "10.0.0.1"}, {DstIP: "10.0.0.2"}}
	delivered := 0
	count := func(ports.PathBulkResult) error { delivered++; return nil }
	_, err := client.Networks.PathsBulkSeq(context.Background(), "n1", queries, ports.PathBulkOptions{}, count)
	if err == nil || !strings.Contains(err.Error(), "1 of 2") {
		t.Fatalf("a stream with 1 result for 2 queries answered %v, want an error saying 1 of 2", err)
	}
	if delivered != 1 || requests.Load() != 1 {
		t.Fatalf("delivered %d results in %d requests, want 1 and 1", delivered, requests.Load())
	}
	delivered = 0
	if _, err := client.Networks.PathsBulkSeq(context.Background(), "n1", queries[:1], ports.PathBulkOptions{}, count); err != nil || delivered != 1 {
		t.Fatalf("a complete stream answered %v with %d results", err, delivered)
	}
}

// Forward reads the alias delete's name parameter as a set, and its framework splits a single value at commas, so the one name
// "a,b" would end the aliases "a" and "b". Such a name is refused and nothing is sent.
func TestDeactivateManyRefusesANameWithAComma(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"aliases":[]}`))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	for _, names := range [][]string{{"prod,staging"}, {"ok", "a,b"}, {","}} {
		if _, _, err := client.Aliases.DeactivateMany(context.Background(), "s1", names); err == nil {
			t.Errorf("DeactivateMany(%q) succeeded", names)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("%d requests were sent for refused names", n)
	}
	if _, _, err := client.Aliases.DeactivateMany(context.Background(), "s1", []string{"ok"}); err != nil || requests.Load() != 1 {
		t.Fatalf("a plain name answered %v after %d requests", err, requests.Load())
	}
}
