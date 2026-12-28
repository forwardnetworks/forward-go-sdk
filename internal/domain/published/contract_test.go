package published_test

import (
	"testing"

	"github.com/forwardnetworks/forward-go-sdk/v26/internal/domain/published"
)

// The root package's tests and the generator in tools/publishedapi are written against these exact signatures, before
// and apart from the code behind them. Pinning each one to a typed variable makes a change of signature a compile error
// here, in the package that made it, rather than in a caller that only builds in the nested module or a slower test.
var (
	_ func(string, []published.Operation) ([]byte, error)                                                                                                          = published.FormatOperations
	_ func([]byte) (string, []published.Operation, error)                                                                                                          = published.ParseOperations
	_ func(string, []published.Property) ([]byte, error)                                                                                                           = published.FormatProperties
	_ func([]byte) (string, []published.Property, error)                                                                                                           = published.ParseProperties
	_ func([]byte) (string, error)                                                                                                                                 = published.HeaderCommit
	_ func([]byte) (string, error)                                                                                                                                 = published.StablePin
	_ func(pins, apiFile, propsFile []byte) []published.Problem                                                                                                    = published.CheckHeaders
	_ func([]byte) ([]published.Claim, error)                                                                                                                      = published.ParseClaims
	_ func([]byte) ([]published.Exclusion, error)                                                                                                                  = published.ParseExclusions
	_ func([]byte) ([]published.Unrecorded, error)                                                                                                                 = published.ParseUnrecorded
	_ func([]published.Operation, published.Request) []published.Operation                                                                                         = published.Match
	_ func(method, route string, req published.Request) bool                                                                                                       = published.OnRoute
	_ func([]published.Operation, published.Request) bool                                                                                                          = published.PlaceholderOnly
	_ func([]published.Operation, []published.Request) published.Label                                                                                             = published.LabelOf
	_ func([]published.Operation, []published.Request) bool                                                                                                        = published.IncludesExperimental
	_ func([]byte) ([]published.Entry, error)                                                                                                                      = published.ParseManifestEntries
	_ func([]byte, []published.LabelResult) ([]byte, error)                                                                                                        = published.ApplyLabels
	_ func([]published.Operation, []published.Claim, []published.Exclusion, map[string][]published.Request) []published.Problem                                    = published.EvaluateCoverage
	_ func([]published.Operation, published.Entry, []published.Recorded, map[string]bool) []published.Request                                                      = published.Counted
	_ func([]published.Operation, []published.Entry, []published.Recorded, map[string]bool, []published.Unrecorded) ([]published.LabelResult, []published.Problem) = published.EvaluateLabels
)

// The five labels are the manifest's "api" values, and the header and placeholder spellings are fixed: the committed
// files, the manifest and the wire goldens carry these exact strings, so a change here is a change to all of them.
func TestTheFixedSpellingsAreTheFilesOwn(t *testing.T) {
	for got, want := range map[published.Label]string{
		published.LabelPublished:    "published",
		published.LabelExperimental: "experimental",
		published.LabelPreview:      "preview",
		published.LabelMixed:        "mixed",
		published.LabelUnverified:   "unverified",
	} {
		if string(got) != want {
			t.Errorf("label %q, want %q", got, want)
		}
	}
	if published.HeaderCommitPrefix != "# commit " {
		t.Errorf("HeaderCommitPrefix = %q", published.HeaderCommitPrefix)
	}
	if published.Placeholder != "v1" {
		t.Errorf("Placeholder = %q, want the synthesizer's v1", published.Placeholder)
	}
	if want := "# Generated by tools/publishedapi"; len(published.GeneratedNotice) < len(want) || published.GeneratedNotice[:len(want)] != want {
		t.Errorf("GeneratedNotice = %q", published.GeneratedNotice)
	}
	// A problem reads as "<subject> (computed api label <label>): <detail>", so a failing test names the entry and its label.
	p := published.Problem{Subject: "GET /api/x", Label: published.LabelMixed, Detail: "api is published"}
	if got, want := p.String(), "GET /api/x (computed api label mixed): api is published"; got != want {
		t.Errorf("Problem.String() = %q, want %q", got, want)
	}
}
