package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The single-tag operations and the tag-to-device changes Forward publishes for 26.11 (device-tags.yaml). Verified against
// Forward's published API files and source, not against a live Forward. The SDK never sends validateDevices=false.

// tagQuery is the query of a device-tag operation: its action or expansion, and snapshotId when the change or read is at a
// snapshot (empty means the network's staging instant, and no snapshotId is sent).
func tagQuery(key, value, snapshotID string) url.Values {
	query := url.Values{key: []string{value}}
	if snapshotID = strings.TrimSpace(snapshotID); snapshotID != "" {
		query.Set("snapshotId", snapshotID)
	}
	return query
}

// Create creates one device tag and returns it as stored. Published addDeviceTag: POST /api/networks/{networkId}/device-tags
// (201).
func (s *DeviceTags) Create(ctx context.Context, networkID string, tag ports.DeviceTagDefinition) (*ports.DeviceTagDefinition, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if tag.Name = strings.TrimSpace(tag.Name); tag.Name == "" {
		return nil, nil, errors.New("forward: device tag name is required")
	}
	if tag.Color != "" && !deviceTagColor.MatchString(tag.Color) {
		return nil, nil, errors.New("forward: device tag color must be #rrggbb")
	}
	path, err := s.client.networkSubPath(networkID, "device-tags")
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path, tag)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "DeviceTags.Create")
	out := new(ports.DeviceTagDefinition)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetTag returns one device tag's definition. Published getDeviceTag: GET /api/networks/{networkId}/device-tags/{tagName}.
func (s *DeviceTags) GetTag(ctx context.Context, networkID, tagName string) (*ports.DeviceTagDefinition, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.tagPath(networkID, tagName)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "DeviceTags.GetTag")
	out := new(ports.DeviceTagDefinition)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetTagWithDevices returns one device tag with the devices that carry it. Published getDeviceTagWithDevices: GET
// /api/networks/{networkId}/device-tags/{tagName}?with=devices, with snapshotId when snapshotID is set.
func (s *DeviceTags) GetTagWithDevices(ctx context.Context, networkID, tagName, snapshotID string) (*ports.DeviceTag, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.tagPath(networkID, tagName)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, withQuery(path, tagQuery("with", "devices", snapshotID)), nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "DeviceTags.GetTagWithDevices")
	out := new(ports.DeviceTag)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// tagDevicesRequest sends one POST of {"devices": [...]} (and more fields in body) to path with query.
func (s *DeviceTags) tagDevicesRequest(ctx context.Context, path string, query url.Values, body any, operation string) (*ports.Response, error) {
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, withQuery(path, query), body)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, operation)
	return s.client.Do(req, nil)
}

// AddTagTo applies one tag to devices. Published addDeviceTagToDevices: POST
// /api/networks/{networkId}/device-tags/{tagName}?action=addTo with {"devices": [...]} (204).
func (s *DeviceTags) AddTagTo(ctx context.Context, networkID, tagName, snapshotID string, devices []string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	devices, err := requiredNames("device name", devices)
	if err != nil {
		return nil, err
	}
	path, err := s.tagPath(networkID, tagName)
	if err != nil {
		return nil, err
	}
	return s.tagDevicesRequest(ctx, path, tagQuery("action", "addTo", snapshotID), map[string][]string{"devices": devices}, "DeviceTags.AddTagTo")
}

// RemoveTagFrom takes one tag off the named devices; an empty list or an empty name is refused. Published
// removeDeviceTagFromDevices: POST /api/networks/{networkId}/device-tags/{tagName}?action=removeFrom (204).
func (s *DeviceTags) RemoveTagFrom(ctx context.Context, networkID, tagName, snapshotID string, devices []string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	devices, err := requiredNames("device name", devices)
	if err != nil {
		return nil, err
	}
	path, err := s.tagPath(networkID, tagName)
	if err != nil {
		return nil, err
	}
	return s.tagDevicesRequest(ctx, path, tagQuery("action", "removeFrom", snapshotID), map[string][]string{"devices": devices}, "DeviceTags.RemoveTagFrom")
}

// RemoveAllFrom REMOVES EVERY tag from the named devices; an empty list or an empty name is refused. Published
// removeAllDeviceTagsFromDevices: POST /api/networks/{networkId}/device-tags?action=removeAllFrom (204).
func (s *DeviceTags) RemoveAllFrom(ctx context.Context, networkID, snapshotID string, devices []string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	devices, err := requiredNames("device name", devices)
	if err != nil {
		return nil, err
	}
	path, err := s.client.networkSubPath(networkID, "device-tags")
	if err != nil {
		return nil, err
	}
	return s.tagDevicesRequest(ctx, path, tagQuery("action", "removeAllFrom", snapshotID), map[string][]string{"devices": devices}, "DeviceTags.RemoveAllFrom")
}

// ReplaceAllFor REPLACES every tag of the named devices with tags: a tag not in tags is removed from them. An empty device
// list is always refused; an empty tag list only with allowEmpty. Published replaceAllDeviceTagsForDevices: POST
// /api/networks/{networkId}/device-tags?action=replaceAllFor with {"devices": [...], "tags": [...]} (204).
func (s *DeviceTags) ReplaceAllFor(ctx context.Context, networkID, snapshotID string, devices, tags []string, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	devices, err := requiredNames("device name", devices)
	if err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(tags), allowEmpty, "tag of the devices"); err != nil {
		return nil, err
	}
	tags, err = optionalNames("tag name", tags)
	if err != nil {
		return nil, err
	}
	path, err := s.client.networkSubPath(networkID, "device-tags")
	if err != nil {
		return nil, err
	}
	return s.tagDevicesRequest(ctx, path, tagQuery("action", "replaceAllFor", snapshotID), map[string][]string{"devices": devices, "tags": tags}, "DeviceTags.ReplaceAllFor")
}
