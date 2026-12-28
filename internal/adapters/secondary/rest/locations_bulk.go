package rest

import (
	"context"
	"errors"
	"net/http"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The bulk location writes and the single-cluster read Forward publishes for 26.11 (network-locations.yaml). Verified against
// Forward's published API files and source (LocationRepo), not against a live Forward.

// CreateAll creates many locations at once, for a network that has none yet. Published putLocations: PUT
// /api/networks/{networkId}/locations with a JSON list (204). Although a PUT it creates and replaces nothing: LocationRepo
// answers 409 ("This network already has N location(s)") when the network has any location, so a resend after a create that
// happened would report a 409 for it. It is therefore resent only after a 429 or a failure to obtain a connection, never after
// a 503 or another failure, even under WithIdempotent.
func (s *Locations) CreateAll(ctx context.Context, networkID string, locations []ports.NewLocation) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if len(locations) == 0 {
		return nil, errors.New("forward: at least one location is required")
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, errors.New("forward: context is nil")
	}
	req, err := s.client.newJSONRequest(withCreateOnce(ctx), http.MethodPut, path, locations)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Locations.CreateAll")
	return s.client.Do(req, nil)
}

// PatchMany applies patches in order, updating the location a patch's ID names or creating one. Published patchLocations:
// PATCH /api/networks/{networkId}/locations with a JSON list (204).
func (s *Locations) PatchMany(ctx context.Context, networkID string, patches []ports.LocationBulkPatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if len(patches) == 0 {
		return nil, errors.New("forward: at least one location patch is required")
	}
	path, err := s.base(networkID)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path, patches)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Locations.PatchMany")
	return s.client.Do(req, nil)
}

// ReplaceClusters REPLACES every device cluster at a location: one not in clusters is removed. Published putDeviceClusters: PUT
// /api/networks/{networkId}/locations/{locationId}/clusters with a JSON list (204).
func (s *Locations) ReplaceClusters(ctx context.Context, networkID, locationID string, clusters []ports.DeviceCluster, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(clusters), allowEmpty, "device cluster at the location"); err != nil {
		return nil, err
	}
	path, err := s.clusterBase(networkID, locationID)
	if err != nil {
		return nil, err
	}
	if clusters == nil {
		clusters = []ports.DeviceCluster{}
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, clusters)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Locations.ReplaceClusters")
	return s.client.Do(req, nil)
}

// GetCluster returns one device cluster of a location; a 404 is an error. Published getDeviceCluster: GET
// /api/networks/{networkId}/locations/{locationId}/clusters/{clusterName}.
func (s *Locations) GetCluster(ctx context.Context, networkID, locationID, clusterName string) (*ports.DeviceCluster, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	base, err := s.clusterBase(networkID, locationID)
	if err != nil {
		return nil, nil, err
	}
	name, err := requiredSegment("device cluster name", clusterName)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, base+"/"+name, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "Locations.GetCluster")
	out := new(ports.DeviceCluster)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
