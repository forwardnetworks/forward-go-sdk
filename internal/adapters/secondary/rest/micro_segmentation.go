package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// MicroSegmentation manages micro-segmentation setups, which collect workloads from a micro-segmentation product; today that is
// Illumio (type=ILLUMIO). Preview, 26.12 and later: appserver MicroSegmentationSetupController (web/.../controller), NewIllumioSetup,
// IllumioSetup, IllumioSetupPatch and IllumioSetupConnectivityTestRequest, read at Forward source f67e2575. Neither of the builds
// the SDK pins (46993a8f, 6bc6d4fb) maps these routes, so a build without them answers ErrEndpointNotServed.
//
// The writes, the tests and the discovery need the org property ILLUMIO_MICRO_SEGMENTATION; a build or org without it refuses them.
// A saved setup is never changed by a test. Setup names are lower-cased by Forward.
type MicroSegmentation service

const microSegmentationRoute = "micro-segmentation-setups"

func (s *MicroSegmentation) base(networkID string) (string, error) {
	return s.client.networkSubPath(networkID, microSegmentationRoute)
}

func (s *MicroSegmentation) setupPath(networkID, name string) (string, error) {
	if name = strings.TrimSpace(name); name == "" {
		return "", errors.New("forward: micro-segmentation setup name is required")
	}
	if !validTestDeviceName(name) {
		return "", fmt.Errorf("forward: %q is not a valid setup name (letters, digits, underscore, dot and dash)", name)
	}
	base, err := s.base(networkID)
	if err != nil {
		return "", err
	}
	return base + "/" + url.PathEscape(name), nil
}

func illumioQuery(extra ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	q.Set("type", "ILLUMIO")
	return "?" + q.Encode()
}

// List returns the network's setups.
func (s *MicroSegmentation) List(ctx context.Context, networkID string) ([]ports.MicroSegmentationSetup, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	result := listResponse[ports.MicroSegmentationSetup]{Keys: []string{"setups"}}
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.List"), &result)
	return result.Items, resp, err
}

// Get returns one setup.
func (s *MicroSegmentation) Get(ctx context.Context, networkID, name string) (*ports.MicroSegmentationSetup, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.MicroSegmentationSetup)
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.Get"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateIllumio adds an Illumio setup; see ports.MicroSegmentation.CreateIllumio.
func (s *MicroSegmentation) CreateIllumio(ctx context.Context, networkID string, input ports.NewIllumioSetup) (*ports.MicroSegmentationSetup, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path+illumioQuery(), input)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.MicroSegmentationSetup)
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.CreateIllumio"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdateIllumio changes a setup; see ports.MicroSegmentation.UpdateIllumio.
func (s *MicroSegmentation) UpdateIllumio(ctx context.Context, networkID, name string, patch ports.IllumioSetupPatch) (*ports.MicroSegmentationSetup, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path+illumioQuery(), patch)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.MicroSegmentationSetup)
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.UpdateIllumio"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Delete removes a setup; see ports.MicroSegmentation.Delete. The route takes no type parameter.
func (s *MicroSegmentation) Delete(ctx context.Context, networkID, name string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "MicroSegmentation.Delete"), nil)
}

// TestIllumio tests a connection that is not saved; see ports.MicroSegmentation.TestIllumio.
func (s *MicroSegmentation) TestIllumio(ctx context.Context, networkID string, test ports.IllumioConnectivityTest) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, err
	}
	if err := test.Validate(); err != nil {
		return nil, err
	}
	path, err := s.client.networkSubPath(networkID, "micro-segmentation-setup-tests")
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path+illumioQuery(), test)
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "MicroSegmentation.TestIllumio"), nil)
}

// TestIllumioSetup tests a saved setup; see ports.MicroSegmentation.TestIllumioSetup.
func (s *MicroSegmentation) TestIllumioSetup(ctx context.Context, networkID, name string, patch *ports.IllumioSetupPatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, err
	}
	var payload any = map[string]any{}
	if patch != nil {
		if err := patch.Validate(); err != nil {
			return nil, err
		}
		payload = patch
	}
	// The route consumes JSON, so an unpatched test still sends an empty object (Forward reads that as no change).
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path+illumioQuery("action", "test"), payload)
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "MicroSegmentation.TestIllumioSetup"), nil)
}

// DiscoverIllumio queues a discovery; see ports.MicroSegmentation.DiscoverIllumio.
func (s *MicroSegmentation) DiscoverIllumio(ctx context.Context, networkID, name string) (string, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return "", nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return "", nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return "", nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path+illumioQuery("action", "discover"), nil)
	if err != nil {
		return "", nil, err
	}
	var out struct {
		TaskID ports.Identifier `json:"taskId"`
	}
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.DiscoverIllumio"), &out)
	if err != nil {
		return "", resp, err
	}
	return out.TaskID.String(), resp, nil
}

// CancelIllumioDiscovery cancels a discovery; see ports.MicroSegmentation.CancelIllumioDiscovery.
func (s *MicroSegmentation) CancelIllumioDiscovery(ctx context.Context, networkID, name string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path+illumioQuery("action", "cancel-discovery"), nil)
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "MicroSegmentation.CancelIllumioDiscovery"), nil)
}

// DiscoveryStatus returns the latest discovery's state; see ports.MicroSegmentation.DiscoveryStatus.
func (s *MicroSegmentation) DiscoveryStatus(ctx context.Context, networkID, name string) (*ports.MicroSegmentationDiscoveryStatus, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path+"?view=discovery", nil)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.MicroSegmentationDiscoveryStatus)
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.DiscoveryStatus"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DiscoveredWorkloads returns one page of discovered workloads; see ports.MicroSegmentation.DiscoveredWorkloads.
func (s *MicroSegmentation) DiscoveredWorkloads(ctx context.Context, networkID, name, search string, offset, limit *int) (*ports.DiscoveredWorkloadPage, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityMicroSegmentationSetups); err != nil {
		return nil, nil, err
	}
	if (offset != nil && *offset < 0) || (limit != nil && *limit < 1) {
		return nil, nil, errors.New("forward: discovered workloads offset cannot be negative and limit must be at least 1")
	}
	path, err := s.setupPath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	q := url.Values{}
	if search != "" {
		q.Set("search", search)
	}
	if offset != nil {
		q.Set("offset", strconv.Itoa(*offset))
	}
	if limit != nil {
		q.Set("limit", strconv.Itoa(*limit))
	}
	path += "/discovered-workloads"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.DiscoveredWorkloadPage)
	resp, err := s.sendObserved(markOperation(req, "MicroSegmentation.DiscoveredWorkloads"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// sendObserved and sendObservedNoBody record the capability as seen once Forward answers, so a later call on a client without a profile
// learns that this build serves the routes.
func (s *MicroSegmentation) sendObserved(req *http.Request, out any) (*ports.Response, error) {
	resp, err := s.client.doRequired(req, out)
	if err == nil {
		s.client.observeCapability(ports.CapabilityMicroSegmentationSetups)
	}
	return resp, err
}

func (s *MicroSegmentation) sendObservedNoBody(req *http.Request, out any) (*ports.Response, error) {
	resp, err := s.client.Do(req, out)
	if err == nil {
		s.client.observeCapability(ports.CapabilityMicroSegmentationSetups)
	}
	return resp, err
}
