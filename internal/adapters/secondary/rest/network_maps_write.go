package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The writes of NetworkMaps. Every one needs EDIT_NETWORK_MAPS, answers 204 with no body unless it says otherwise, and is Preview:
// appserver NetworkMapController (NetworkMapPatch, NetworkMapDevicePatch, NetworkMapInterfaceSettingsPatch, NetworkMapHiddenLinksPatch,
// LinkAppearanceRuleDefPatch, NetworkMapDirectoryPatch), read at the three pinned builds, which map the same routes. A patch is refused
// before any request when it changes nothing or Forward would refuse it for a reason the SDK can see.

// send makes one write request with an optional JSON body and decodes an optional reply.
func (s *NetworkMaps) send(ctx context.Context, method, path string, query url.Values, payload any, operation string, out any) (*ports.Response, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var (
		req *http.Request
		err error
	)
	if payload == nil {
		req, err = s.client.NewRequest(ctx, method, path, nil)
	} else {
		req, err = s.client.newJSONRequest(ctx, method, path, payload)
	}
	if err != nil {
		return nil, err
	}
	return s.client.Do(markOperation(req, operation), out)
}

func (s *NetworkMaps) directoryPath(networkID, path string) (string, error) {
	if err := ports.ValidateDirectoryPath(path); err != nil {
		return "", err
	}
	// The directory is ONE path segment: its slashes travel as %2F, as Forward's own tests send them.
	return s.client.networkSubPath(networkID, "map-directories", url.PathEscape(path))
}

func (s *NetworkMaps) ruleSegments(_, ruleID string) (string, error) {
	if ruleID = strings.TrimSpace(ruleID); ruleID == "" {
		return "", errors.New("forward: link appearance rule ID is required")
	}
	return ruleID, nil
}

// Create adds a map; see ports.NetworkMaps.Create.
func (s *NetworkMaps) Create(ctx context.Context, networkID, directory string, newMap ports.NewNetworkMap) (*ports.NetworkMapInfo, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := newMap.Validate(); err != nil {
		return nil, nil, err
	}
	var query url.Values
	if directory = strings.TrimSpace(directory); directory != "" {
		if err := ports.ValidateDirectoryPath(directory); err != nil {
			return nil, nil, err
		}
		query = url.Values{"directory": []string{directory}}
	}
	path, err := s.client.networkSubPath(networkID, "maps")
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.NetworkMapInfo)
	resp, err := s.send(ctx, http.MethodPost, path, query, newMap, "NetworkMaps.Create", out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Update changes a map; see ports.NetworkMaps.Update.
func (s *NetworkMaps) Update(ctx context.Context, networkID, mapID string, patch ports.NetworkMapPatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	path, err := s.mapPath(networkID, mapID)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodPatch, path, nil, patch, "NetworkMaps.Update", nil)
}

// Delete removes a map; see ports.NetworkMaps.Delete.
func (s *NetworkMaps) Delete(ctx context.Context, networkID, mapID string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.mapPath(networkID, mapID)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodDelete, path, nil, nil, "NetworkMaps.Delete", nil)
}

// editSnapshotScoped is the shared body of the three PATCH routes that need a snapshot.
func (s *NetworkMaps) editSnapshotScoped(ctx context.Context, networkID, mapID, snapshotID, sub, operation string, patch interface{ Validate() error }) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	path, err := s.mapPath(networkID, mapID, sub)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodPatch, path, snapshotQuery(snapshotID), patch, operation, nil)
}

// EditDevices puts devices on a map and takes them off; see ports.NetworkMaps.EditDevices.
func (s *NetworkMaps) EditDevices(ctx context.Context, networkID, mapID, snapshotID string, patch ports.NetworkMapDevicePatch) (*ports.Response, error) {
	return s.editSnapshotScoped(ctx, networkID, mapID, snapshotID, "devices", "NetworkMaps.EditDevices", patch)
}

// EditInterfaceSettings sets and clears per-interface display settings; see ports.NetworkMaps.EditInterfaceSettings.
func (s *NetworkMaps) EditInterfaceSettings(ctx context.Context, networkID, mapID, snapshotID string, patch ports.NetworkMapInterfaceSettingsPatch) (*ports.Response, error) {
	return s.editSnapshotScoped(ctx, networkID, mapID, snapshotID, "interface-settings", "NetworkMaps.EditInterfaceSettings", patch)
}

// EditHiddenLinks hides and shows links; see ports.NetworkMaps.EditHiddenLinks.
func (s *NetworkMaps) EditHiddenLinks(ctx context.Context, networkID, mapID, snapshotID string, patch ports.NetworkMapHiddenLinksPatch) (*ports.Response, error) {
	return s.editSnapshotScoped(ctx, networkID, mapID, snapshotID, "hidden-links", "NetworkMaps.EditHiddenLinks", patch)
}

// LinkAppearanceRules lists a map's rules; see ports.NetworkMaps.LinkAppearanceRules.
func (s *NetworkMaps) LinkAppearanceRules(ctx context.Context, networkID, mapID string) ([]ports.LinkAppearanceRule, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.mapPath(networkID, mapID, "link-appearance-rules")
	if err != nil {
		return nil, nil, err
	}
	out := listResponse[ports.LinkAppearanceRule]{Keys: []string{"linkAppearanceRules"}}
	resp, err := s.get(ctx, path, nil, "NetworkMaps.LinkAppearanceRules", &out)
	if err != nil {
		return nil, resp, err
	}
	if out.Items == nil {
		out.Items = []ports.LinkAppearanceRule{}
	}
	return out.Items, resp, nil
}

// LinkAppearanceRule returns one rule; see ports.NetworkMaps.LinkAppearanceRule.
func (s *NetworkMaps) LinkAppearanceRule(ctx context.Context, networkID, mapID, ruleID string) (*ports.LinkAppearanceRule, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	ruleID, err := s.ruleSegments(mapID, ruleID)
	if err != nil {
		return nil, nil, err
	}
	path, err := s.mapPath(networkID, mapID, "link-appearance-rules", url.PathEscape(ruleID))
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.LinkAppearanceRule)
	resp, err := s.get(ctx, path, nil, "NetworkMaps.LinkAppearanceRule", out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// AddLinkAppearanceRule appends a rule; see ports.NetworkMaps.AddLinkAppearanceRule.
func (s *NetworkMaps) AddLinkAppearanceRule(ctx context.Context, networkID, mapID string, rule ports.LinkAppearanceRuleDef) (*ports.LinkAppearanceRule, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := rule.Validate(); err != nil {
		return nil, nil, err
	}
	path, err := s.mapPath(networkID, mapID, "link-appearance-rules")
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.LinkAppearanceRule)
	resp, err := s.send(ctx, http.MethodPost, path, nil, rule, "NetworkMaps.AddLinkAppearanceRule", out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// EditLinkAppearanceRule changes one rule; see ports.NetworkMaps.EditLinkAppearanceRule.
func (s *NetworkMaps) EditLinkAppearanceRule(ctx context.Context, networkID, mapID, ruleID string, patch ports.LinkAppearanceRulePatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	ruleID, err := s.ruleSegments(mapID, ruleID)
	if err != nil {
		return nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	path, err := s.mapPath(networkID, mapID, "link-appearance-rules", url.PathEscape(ruleID))
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodPatch, path, nil, patch, "NetworkMaps.EditLinkAppearanceRule", nil)
}

// DeleteLinkAppearanceRule removes one rule; see ports.NetworkMaps.DeleteLinkAppearanceRule.
func (s *NetworkMaps) DeleteLinkAppearanceRule(ctx context.Context, networkID, mapID, ruleID string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	ruleID, err := s.ruleSegments(mapID, ruleID)
	if err != nil {
		return nil, err
	}
	path, err := s.mapPath(networkID, mapID, "link-appearance-rules", url.PathEscape(ruleID))
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodDelete, path, nil, nil, "NetworkMaps.DeleteLinkAppearanceRule", nil)
}

// CreateDirectory adds a map directory; see ports.NetworkMaps.CreateDirectory.
func (s *NetworkMaps) CreateDirectory(ctx context.Context, networkID, path string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if path == "/" {
		return nil, errors.New("forward: the root map directory already exists")
	}
	p, err := s.directoryPath(networkID, path)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodPut, p, nil, nil, "NetworkMaps.CreateDirectory", nil)
}

// EditDirectory renames or moves a directory and moves maps into it; see ports.NetworkMaps.EditDirectory.
func (s *NetworkMaps) EditDirectory(ctx context.Context, networkID, path string, patch ports.NetworkMapDirectoryPatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if patch.Path == "" && len(patch.MapIDsToMove) == 0 {
		return nil, errors.New("forward: network map directory patch changes nothing")
	}
	if patch.Path != "" {
		if patch.Path == "/" {
			return nil, errors.New("forward: a map directory cannot be moved to \"/\"")
		}
		if err := ports.ValidateDirectoryPath(patch.Path); err != nil {
			return nil, err
		}
	}
	p, err := s.directoryPath(networkID, path)
	if err != nil {
		return nil, err
	}
	return s.send(ctx, http.MethodPatch, p, nil, patch, "NetworkMaps.EditDirectory", nil)
}

// DeleteDirectory removes a directory; see ports.NetworkMaps.DeleteDirectory.
func (s *NetworkMaps) DeleteDirectory(ctx context.Context, networkID, path string, deleteMaps bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if path == "/" {
		return nil, errors.New("forward: the root map directory cannot be deleted")
	}
	p, err := s.directoryPath(networkID, path)
	if err != nil {
		return nil, err
	}
	var query url.Values
	if deleteMaps {
		query = url.Values{"deleteMaps": []string{"true"}}
	}
	return s.send(ctx, http.MethodDelete, p, query, nil, "NetworkMaps.DeleteDirectory", nil)
}
