package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The bulk writes and the connectivity tests of controller-managed setups Forward publishes for 26.11
// (controller-managed-setups.yaml). Verified against Forward's published API files and source, not against a live Forward.

// controllerSelection trims a selection and refuses one that names nothing, or carries an empty name in either list.
func controllerSelection(selection ports.ControllerAndManagedDeviceSelection) (ports.ControllerAndManagedDeviceSelection, error) {
	names, err := optionalNames("device name", selection.Names)
	if err != nil {
		return selection, err
	}
	setups, err := optionalNames("setup name", selection.SetupNames)
	if err != nil {
		return selection, err
	}
	if len(names) == 0 && len(setups) == 0 {
		return selection, errors.New("forward: the selection names no controller, managed device or setup")
	}
	out := ports.ControllerAndManagedDeviceSelection{}
	if len(names) > 0 {
		out.Names = names
	}
	if len(setups) > 0 {
		out.SetupNames = setups
	}
	return out, nil
}

// PatchMany applies ONE update to every selected controller and managed device. Published patchControllersAndManagedDevices:
// PATCH /api/networks/{networkId}/controller-managed-setups with {"names", "setupNames", "update"} (204).
func (s *ControllerManagedSetups) PatchMany(ctx context.Context, networkID string, selection ports.ControllerAndManagedDeviceSelection, update ports.ControllerManagedDevicesUpdate) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	selection, err := controllerSelection(selection)
	if err != nil {
		return nil, err
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path, struct {
		Names      []string                             `json:"names,omitempty"`
		SetupNames []string                             `json:"setupNames,omitempty"`
		Update     ports.ControllerManagedDevicesUpdate `json:"update"`
	}{selection.Names, selection.SetupNames, update})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "ControllerManagedSetups.PatchMany")
	return s.client.Do(req, nil)
}

// DeleteMany DELETES what selection names: whole setups by setup name, controllers and managed devices by device name.
// Published deleteControllersAndManagedDevices: POST /api/networks/{networkId}/controller-managed-setups?action=delete (204).
func (s *ControllerManagedSetups) DeleteMany(ctx context.Context, networkID string, selection ports.ControllerAndManagedDeviceSelection) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	selection, err := controllerSelection(selection)
	if err != nil {
		return nil, err
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, withQuery(path, url.Values{"action": []string{"delete"}}), selection)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "ControllerManagedSetups.DeleteMany")
	return s.client.Do(req, nil)
}

// TestSetup tests a controller before its setup is saved and returns the result. Published testControllerManagedSetup: POST
// /api/networks/{networkId}/controller-managed-setup-tests.
func (s *ControllerManagedSetups) TestSetup(ctx context.Context, networkID string, request ports.ControllerManagedSetupTestRequest) (*ports.SourceConnectivityResult, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(request.ID) == "" || strings.TrimSpace(request.Host) == "" {
		return nil, nil, errors.New("forward: a controller test needs the controller's id and host")
	}
	path, err := s.client.networkSubPath(networkID, "controller-managed-setup-tests")
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path, request)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "ControllerManagedSetups.TestSetup")
	out := new(ports.SourceConnectivityResult)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

func (s *ControllerManagedSetups) testMember(ctx context.Context, networkID, setupName, kind, memberName, what, operation string) (*ports.Response, error) {
	setup, err := requiredSegment("setup name", setupName)
	if err != nil {
		return nil, err
	}
	member, err := requiredSegment(what, memberName)
	if err != nil {
		return nil, err
	}
	base, err := s.base(networkID)
	if err != nil {
		return nil, err
	}
	path := base + "/" + setup + "/" + kind + "/" + member
	req, err := s.client.NewRequest(ctx, http.MethodPost, withQuery(path, url.Values{"action": []string{"test"}}), nil)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, operation)
	return s.client.Do(req, nil)
}

// TestController queues a connectivity test of one controller of a setup. Published testControllerDevice: POST
// /api/networks/{networkId}/controller-managed-setups/{setupName}/controllers/{name}?action=test (204).
func (s *ControllerManagedSetups) TestController(ctx context.Context, networkID, setupName, controllerName string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	return s.testMember(ctx, networkID, setupName, "controllers", controllerName, "controller name", "ControllerManagedSetups.TestController")
}

// TestManagedDevice queues a connectivity test of one managed device of a setup. Published testManagedDevice: POST
// /api/networks/{networkId}/controller-managed-setups/{setupName}/managed-devices/{name}?action=test (204).
func (s *ControllerManagedSetups) TestManagedDevice(ctx context.Context, networkID, setupName, deviceName string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	return s.testMember(ctx, networkID, setupName, "managed-devices", deviceName, "managed device name", "ControllerManagedSetups.TestManagedDevice")
}
