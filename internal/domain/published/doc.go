// Package published holds the rules that relate the SDK's requests to the operations Forward publishes in its OpenAPI
// files (api/apis/*.yaml at the stable pin of scripts/forward-pins): the line formats of the generated and hand-kept
// files under testdata, the rule that says when a request is a published operation, the check that every published
// operation is sent or excluded, and the label each coverage manifest route carries.
//
// The package is pure: it reads and returns values and byte slices, and does no I/O. Like domain/, it uses the standard
// library only and never imports net/http, net/url, os or os/exec. It is internal, so it adds nothing to the SDK's public
// API; the root package's tests and the generator in tools/publishedapi (a nested module) use it.
//
// The files it reads and writes:
//
//	testdata/published_api.txt         generated: one line per published operation (FormatOperations, ParseOperations)
//	testdata/published_properties.txt  generated: one line per request or response property (FormatProperties, ParseProperties)
//	testdata/published_operations.txt  kept by hand: which exported method sends each operation (ParseClaims)
//	testdata/published_excluded.txt    kept by hand: the operations deliberately not sent, with a reason (ParseExclusions)
//	testdata/label_unrecorded.txt      kept by hand: manifest entries no request can be recorded for (ParseUnrecorded)
//
// Until built, each function returns an error, an empty result or a "not implemented" problem; none panics. An empty
// result is also the right answer to some questions, so a test of a refusal needs a case that must be accepted.
package published
