package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The bulk add and the bulk deletes of classic devices Forward publishes for 26.11 (classic-devices.yaml). Verified against
// Forward's published API files and source, not against a live Forward.

func (s *ClassicDevices) batchAction(ctx context.Context, networkID, action string, body any, operation string) (*ports.Response, error) {
	path, err := classicDevicesPath(s.client, networkID)
	if err != nil {
		return nil, err
	}
	req, err := s.client.bodyRequest(ctx, http.MethodPost, withQuery(path, url.Values{"action": []string{action}}), body)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, operation)
	return s.client.Do(req, nil)
}

// AddMany adds new classic devices in one request. Published addClassicDevices: POST
// /api/networks/{networkId}/classic-devices?action=addBatch with a JSON list (204).
func (s *ClassicDevices) AddMany(ctx context.Context, networkID string, devices []ports.NewClassicDevice) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return nil, errors.New("forward: at least one classic device is required")
	}
	for i, device := range devices {
		if strings.TrimSpace(device.Name) == "" || strings.TrimSpace(device.Host) == "" {
			return nil, fmt.Errorf("forward: classic device %d needs a name and a host", i)
		}
	}
	return s.batchAction(ctx, networkID, "addBatch", devices, "ClassicDevices.AddMany")
}

// DeleteMany DELETES the named classic devices; an empty list or an empty name is refused. Published deleteClassicDevices: POST
// /api/networks/{networkId}/classic-devices?action=deleteBatch with {"names": [...]} (204).
func (s *ClassicDevices) DeleteMany(ctx context.Context, networkID string, names []string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	names, err := requiredNames("device name", names)
	if err != nil {
		return nil, err
	}
	return s.batchAction(ctx, networkID, "deleteBatch", map[string][]string{"names": names}, "ClassicDevices.DeleteMany")
}

// DeleteAll DELETES EVERY classic device of the network. Published deleteAllClassicDevices: POST
// /api/networks/{networkId}/classic-devices?action=deleteAll (204).
func (s *ClassicDevices) DeleteAll(ctx context.Context, networkID string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	return s.batchAction(ctx, networkID, "deleteAll", nil, "ClassicDevices.DeleteAll")
}
