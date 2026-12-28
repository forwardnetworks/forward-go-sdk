package domain

import (
	"encoding/json"
	"errors"
	"strings"
)

// Micro-segmentation setups: a source that collects workloads from a micro-segmentation product. Illumio is the only type today
// (type=ILLUMIO). Preview, 26.12 and later: appserver MicroSegmentationSetupController, NewIllumioSetup, IllumioSetup and
// IllumioSetupPatch as of Forward source f67e2575; the routes are not in the 26.11 builds.

// MicroSegmentationTypeIllumio is the type query parameter every Illumio route sends.
const MicroSegmentationTypeIllumio = "ILLUMIO"

// MicroSegmentationTestResult is the last connectivity test saved with a setup. Error is Forward's connectivity-test error object,
// left as it came; it is absent when the test passed.
type MicroSegmentationTestResult struct {
	SavedAt string          `json:"savedAt,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

// Passed reports whether the saved test stated no error.
func (r MicroSegmentationTestResult) Passed() bool {
	return len(r.Error) == 0 || string(r.Error) == "null"
}

// MicroSegmentationSetup is a setup as Forward returns it, with its discovered-workload count. The Illumio fields are empty on a
// type this SDK does not know.
type MicroSegmentationSetup struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	// Collect is nil when the read did not state it, which Forward treats as true.
	Collect       *bool      `json:"collect,omitempty"`
	CollectorID   Identifier `json:"collectorId,omitempty"`
	ProxyServerID string     `json:"proxyServerId,omitempty"`
	// Attribution says who created or last changed the setup; left as Forward sent it.
	Attribution json.RawMessage `json:"attribution,omitempty"`

	PceURL        string   `json:"pceUrl,omitempty"`
	IllumioOrgID  string   `json:"illumioOrgId,omitempty"`
	APIKeyID      string   `json:"apiKeyId,omitempty"`
	AutoDetect    bool     `json:"autoDetect"`
	WorkloadHrefs []string `json:"workloadHrefs,omitempty"`
	// TestResult is nil until a test result is saved with the setup.
	TestResult              *MicroSegmentationTestResult `json:"testResult,omitempty"`
	DiscoveredWorkloadCount int                          `json:"discoveredWorkloadCount"`
}

// NewIllumioSetup is the create body (NewIllumioSetup). Empty strings and nil pointers send nothing, so Forward's own default
// applies: collect true, autoDetect true, no workload selection.
type NewIllumioSetup struct {
	Name string `json:"name"`
	// PceURL must be an https URL with a host, e.g. https://pce.example.com:8443.
	PceURL       string `json:"pceUrl"`
	IllumioOrgID string `json:"illumioOrgId"`
	// APIKeyID is the id of a LOGIN HTTP credential: the Illumio API key id as the user name and its secret as the password.
	APIKeyID string `json:"apiKeyId"`
	// CollectorID is Forward's numeric collector id; empty uses the network's default collector.
	CollectorID   string `json:"collectorId,omitempty"`
	ProxyServerID string `json:"proxyServerId,omitempty"`
	Collect       *bool  `json:"collect,omitempty"`
	AutoDetect    *bool  `json:"autoDetect,omitempty"`
	// WorkloadHrefs are the workload IDs collected when AutoDetect is false.
	WorkloadHrefs []string `json:"workloadHrefs,omitempty"`
}

// CheckPceURL applies Forward's rule for a PCE URL: https, with a host.
func CheckPceURL(pceURL string) error {
	rest, ok := cutPrefixFold(strings.TrimSpace(pceURL), "https://")
	if !ok || rest == "" || strings.HasPrefix(rest, "/") || strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "?") {
		return errors.New("forward: pceUrl must be an https URL with a host")
	}
	return nil
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return s, false
	}
	return s[len(prefix):], true
}

// Validate checks what Forward would refuse as a missing or malformed required field.
func (n NewIllumioSetup) Validate() error {
	if strings.TrimSpace(n.Name) == "" {
		return errors.New("forward: micro-segmentation setup name is required")
	}
	if err := CheckPceURL(n.PceURL); err != nil {
		return err
	}
	if strings.TrimSpace(n.IllumioOrgID) == "" {
		return errors.New("forward: illumioOrgId is required")
	}
	if strings.TrimSpace(n.APIKeyID) == "" {
		return errors.New("forward: apiKeyId is required (a LOGIN http credential)")
	}
	return nil
}

// IllumioSetupPatch changes a setup (IllumioSetupPatch). A nil field is not sent and stays as it is; Forward has no way for this
// SDK to clear collectorId or proxyServerId, so an empty string is refused rather than sent.
//
// Forward clears what the change makes stale: a new PCE address or org clears the workload selection and the saved test result,
// a new credential, collector or proxy clears the saved test result, and turning autoDetect off clears the selection unless the
// patch sets WorkloadHrefs. Send WorkloadHrefs together with such a change to keep a selection.
type IllumioSetupPatch struct {
	Name          *string   `json:"name,omitempty"`
	Collect       *bool     `json:"collect,omitempty"`
	CollectorID   *string   `json:"collectorId,omitempty"`
	ProxyServerID *string   `json:"proxyServerId,omitempty"`
	PceURL        *string   `json:"pceUrl,omitempty"`
	IllumioOrgID  *string   `json:"illumioOrgId,omitempty"`
	APIKeyID      *string   `json:"apiKeyId,omitempty"`
	AutoDetect    *bool     `json:"autoDetect,omitempty"`
	WorkloadHrefs *[]string `json:"workloadHrefs,omitempty"`
}

// Validate refuses a patch that changes nothing or that Forward would refuse for a reason visible here.
func (p IllumioSetupPatch) Validate() error {
	if p.Name == nil && p.Collect == nil && p.CollectorID == nil && p.ProxyServerID == nil && p.PceURL == nil &&
		p.IllumioOrgID == nil && p.APIKeyID == nil && p.AutoDetect == nil && p.WorkloadHrefs == nil {
		return errors.New("forward: the Illumio setup patch changes nothing")
	}
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"name", p.Name}, {"collectorId", p.CollectorID}, {"proxyServerId", p.ProxyServerID},
		{"illumioOrgId", p.IllumioOrgID}, {"apiKeyId", p.APIKeyID},
	} {
		if field.value != nil && strings.TrimSpace(*field.value) == "" {
			return errors.New("forward: Illumio setup patch " + field.name + " cannot be empty")
		}
	}
	if p.PceURL != nil {
		return CheckPceURL(*p.PceURL)
	}
	return nil
}

// IllumioConnectivityTest is the body of a test of a connection that is not saved. ID names the test in Forward's
// CONNECTIVITY_TEST_RESULT event; Forward uses a random one for a setup not saved yet, so any non-empty name will do.
type IllumioConnectivityTest struct {
	ID            string `json:"id"`
	PceURL        string `json:"pceUrl"`
	IllumioOrgID  string `json:"illumioOrgId"`
	APIKeyID      string `json:"apiKeyId"`
	CollectorID   string `json:"collectorId,omitempty"`
	ProxyServerID string `json:"proxyServerId,omitempty"`
}

// Validate checks the required fields.
func (t IllumioConnectivityTest) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return errors.New("forward: connectivity test id is required")
	}
	return NewIllumioSetup{Name: t.ID, PceURL: t.PceURL, IllumioOrgID: t.IllumioOrgID, APIKeyID: t.APIKeyID}.Validate()
}

// Illumio discovery states (DiscoveryStatus.State).
const (
	DiscoveryNone      = "NONE"
	DiscoveryQueued    = "QUEUED"
	DiscoveryRunning   = "RUNNING"
	DiscoverySucceeded = "SUCCEEDED"
	DiscoveryFailed    = "FAILED"
	DiscoveryCanceled  = "CANCELED"
)

// MicroSegmentationDiscoveryStatus is the state of a setup's latest workload discovery since the app server started. StartedAt is
// empty when State is NONE; Error is set when State is FAILED.
type MicroSegmentationDiscoveryStatus struct {
	State     string `json:"state"`
	StartedAt string `json:"startedAt,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Active reports whether the discovery is queued or running.
func (s MicroSegmentationDiscoveryStatus) Active() bool {
	return s.State == DiscoveryQueued || s.State == DiscoveryRunning
}

// DiscoveredWorkload is one workload a discovery found. Labels are left as Forward sent them.
type DiscoveredWorkload struct {
	// Href is the workload ID, the last segment of its PCE href.
	Href string `json:"href"`
	// Name is the Illumio name, else the hostname, else the href.
	Name string `json:"name"`
	// DeviceName is the name a snapshot gives the workload's device; empty when the workload has neither an Illumio name nor a
	// hostname, since snapshots have no device for it.
	DeviceName  string            `json:"deviceName,omitempty"`
	IPAddresses []string          `json:"ipAddresses,omitempty"`
	Labels      []json.RawMessage `json:"labels,omitempty"`
}

// DiscoveredWorkloadPage is one page of discovered workloads; TotalCount counts every match, not just this page.
type DiscoveredWorkloadPage struct {
	Workloads  []DiscoveredWorkload `json:"workloads"`
	TotalCount int                  `json:"totalCount"`
}
