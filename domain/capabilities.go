package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Capability names a Forward feature whose availability or wire contract can
// differ between appserver builds.
type Capability string

const (
	CapabilityWorkspaceNetworks           Capability = "workspace-networks"
	CapabilitySnapshotSubsetExport        Capability = "snapshot-subset-export"
	CapabilitySnapshotMultipartMerge      Capability = "snapshot-multipart-merge"
	CapabilityPersistentSnapshotChecks    Capability = "persistent-snapshot-checks"
	CapabilityPredict                     Capability = "predict"
	CapabilityStructuredBGPAdvertisements Capability = "structured-bgp-advertisements"
	CapabilityCollectorProgress           Capability = "collector-progress"

	// The capabilities below gate routes that only some of the pinned Forward builds serve (testdata/route_builds.txt), so
	// each belongs to those routes' methods alone: cmd/routecheck derives the capability table from them and ignores a
	// capability that a route served everywhere also needs.
	CapabilityL3TransitNetworks Capability = "l3-transit-networks"
	CapabilityConfigNodes       Capability = "config-nodes"
	CapabilityBGPPrefix         Capability = "bgp-prefix"

	// CapabilityMicroSegmentationSetups gates the Illumio setup and discovery routes, which 26.12 serves and 26.11.2 does not.
	CapabilityMicroSegmentationSetups Capability = "micro-segmentation-setups"

	// CapabilitySecretStores gates the secret store routes (HashiCorp Vault KV2), which 26.12 serves and 26.11.2 does not.
	CapabilitySecretStores Capability = "secret-stores"
)

// ErrUnsupportedOnBuild matches, with errors.Is, the error a gated method returns, before any request, when the profile
// says the Forward build does not have the capability.
var ErrUnsupportedOnBuild = errors.New("forward: not supported on this Forward build")

// CapabilitySupport is deliberately tri-state. Unknown means the SDK has not
// been given a build profile and will attempt the endpoint; it never guesses
// that primary and stable expose the same contract.
type CapabilitySupport string

const (
	CapabilityUnknown     CapabilitySupport = "unknown"
	CapabilitySupported   CapabilitySupport = "supported"
	CapabilityUnsupported CapabilitySupport = "unsupported"
)

// CapabilityProfile describes one deployment track/build. Features should be
// populated from a tested compatibility matrix maintained by the consumer.
// Successful SDK calls add runtime evidence without mutating this input value.
type CapabilityProfile struct {
	Track    string
	Build    string
	Release  string
	Features map[Capability]CapabilitySupport
}

// CapabilityStatus is the current support state and how it was learned.
type CapabilityStatus struct {
	Capability Capability
	Support    CapabilitySupport
	Source     string
}

// UnsupportedCapabilityError is returned before a request when the selected
// build profile explicitly marks a feature unsupported.
type UnsupportedCapabilityError struct {
	Capability Capability
	Track      string
	Build      string
}

func (e *UnsupportedCapabilityError) Error() string {
	if e == nil {
		return "forward: unsupported capability"
	}
	detail := strings.TrimSpace(strings.Join([]string{e.Track, e.Build}, " "))
	if detail == "" {
		return fmt.Sprintf("forward: capability %q is unsupported", e.Capability)
	}
	return fmt.Sprintf("forward: capability %q is unsupported by %s", e.Capability, detail)
}

// Is reports that an unsupported capability is ErrUnsupportedOnBuild.
func (e *UnsupportedCapabilityError) Is(target error) bool { return target == ErrUnsupportedOnBuild }
