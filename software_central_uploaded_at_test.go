package forward

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Forward fwd dd27035e541c changed uploadedAt from epoch milliseconds to ISO-8601 text. Older builds still send the
// number, and one unreadable stamp must not lose the whole catalog.
func TestDeploymentArtifactUploadedAtForms(t *testing.T) {
	cases := []struct {
		name, wire string
		want       int64
	}{
		{"epoch milliseconds", `1655707755000`, 1655707755000},
		{"ISO-8601", `"2022-06-20T06:49:15Z"`, 1655707755000},
		{"ISO-8601 with millis", `"2022-06-20T06:49:15.123Z"`, 1655707755123},
		{"null", `null`, 0},
		{"unreadable text", `"yesterday"`, 0},
		{"unreadable type", `{}`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[{"id":"1","name":"fwd","versions":[{"id":"4","version":"2.3.1-02","uploadedAt":` + tc.wire + `}]}]`))
			}))
			defer server.Close()
			got, _, err := newTestClient(t, server.URL).SoftwareCentral.ListDeploymentArtifacts(context.Background(), "")
			if err != nil {
				t.Fatal(err)
			}
			v := got[0].Versions[0]
			if v.UploadedAt != tc.want || v.Version != "2.3.1-02" || string(v.ID) != "4" {
				t.Fatalf("got %+v, want uploadedAt %d", v, tc.want)
			}
		})
	}
}
