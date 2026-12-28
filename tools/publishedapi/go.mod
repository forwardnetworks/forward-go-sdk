module github.com/forwardnetworks/forward-go-sdk/v26/tools/publishedapi

go 1.24.0

require (
	github.com/forwardnetworks/forward-go-sdk/v26 v26.0.0-00010101000000-000000000000
	go.yaml.in/yaml/v3 v3.0.4
)

// The generator uses the SDK's line formats from this checkout, never a published version.
replace github.com/forwardnetworks/forward-go-sdk/v26 => ../..
