package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// The encryptors, the connection routes and the whole-collection replacements of the synthetic devices, as Forward publishes
// them for 26.11 (encryptors.yaml, internet-node.yaml, intranet-nodes.yaml, l2vpns.yaml, l3vpns.yaml). Verified against
// Forward's published API files and source (EncryptorController, EncryptorService), not against a live Forward.

func (s *SyntheticNodes) encryptorsPath(networkID string) (string, error) {
	return s.client.networkSubPath(networkID, "encryptors")
}

func (s *SyntheticNodes) encryptorPath(networkID, deviceName string) (string, error) {
	base, err := s.encryptorsPath(networkID)
	if err != nil {
		return "", err
	}
	name, err := requiredSegment("encryptor name", deviceName)
	if err != nil {
		return "", err
	}
	return base + "/" + name, nil
}

// encryptorAbsent reports whether err is the 404 of an encryptor that does not exist: a 404 that is neither a route this
// deployment does not serve (IsGone excludes that) nor a missing network. EncryptorController.getEncryptor and
// EncryptorService.deleteEncryptor answer it with NotFoundException("No encryptor named <name>").
func encryptorAbsent(err error) bool {
	return ports.IsGone(err) && !errors.Is(err, ports.ErrNetworkNotFound)
}

// ListEncryptors returns the network's encryptors. Published getEncryptors: GET /api/networks/{networkId}/encryptors
// ({"encryptors": [...]}).
func (s *SyntheticNodes) ListEncryptors(ctx context.Context, networkID string) ([]ports.Encryptor, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.encryptorsPath(networkID)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.ListEncryptors")
	result := listResponse[ports.Encryptor]{Keys: []string{"encryptors"}, AllowEmptyObject: true}
	resp, err := s.client.doRequired(req, &result)
	if err != nil {
		return nil, resp, err
	}
	return result.Items, resp, nil
}

// GetEncryptor returns one encryptor, or (nil, nil) when the network has no encryptor of that name. Published getEncryptor:
// GET /api/networks/{networkId}/encryptors/{deviceName}. Forward matches the name ignoring case.
func (s *SyntheticNodes) GetEncryptor(ctx context.Context, networkID, deviceName string) (*ports.Encryptor, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.encryptorPath(networkID, deviceName)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.GetEncryptor")
	out := new(ports.Encryptor)
	resp, err := s.client.doRequired(req, out)
	if encryptorAbsent(err) {
		return nil, resp, nil
	}
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// ReplaceEncryptors REPLACES every encryptor of the network: one not in encryptors is removed. Published putEncryptors: PUT
// /api/networks/{networkId}/encryptors with {"encryptors": [...]} (204).
func (s *SyntheticNodes) ReplaceEncryptors(ctx context.Context, networkID string, encryptors []ports.Encryptor, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(encryptors), allowEmpty, "encryptor"); err != nil {
		return nil, err
	}
	path, err := s.encryptorsPath(networkID)
	if err != nil {
		return nil, err
	}
	if encryptors == nil {
		encryptors = []ports.Encryptor{}
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, map[string][]ports.Encryptor{"encryptors": encryptors})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.ReplaceEncryptors")
	return s.client.Do(req, nil)
}

// PutEncryptor adds an encryptor or replaces the whole one of that name. Published putEncryptor: PUT
// /api/networks/{networkId}/encryptors/{deviceName} (204). Forward refuses a body whose name differs from the path, so an
// encryptor with no name takes the path's.
func (s *SyntheticNodes) PutEncryptor(ctx context.Context, networkID, deviceName string, encryptor ports.Encryptor) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.encryptorPath(networkID, deviceName)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(encryptor.Name) == "" {
		encryptor.Name = strings.TrimSpace(deviceName)
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, encryptor)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.PutEncryptor")
	return s.client.Do(req, nil)
}

// PatchEncryptor changes the stated parts of one encryptor and returns it as Forward now holds it. Published patchEncryptor:
// PATCH /api/networks/{networkId}/encryptors/{deviceName}.
func (s *SyntheticNodes) PatchEncryptor(ctx context.Context, networkID, deviceName string, patch ports.EncryptorPatch) (*ports.Encryptor, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.encryptorPath(networkID, deviceName)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path, patch)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.PatchEncryptor")
	out := new(ports.Encryptor)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DeleteEncryptor removes one encryptor; one that is already absent counts as success. Published deleteEncryptor: DELETE
// /api/networks/{networkId}/encryptors/{deviceName} (204).
func (s *SyntheticNodes) DeleteEncryptor(ctx context.Context, networkID, deviceName string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.encryptorPath(networkID, deviceName)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.DeleteEncryptor")
	resp, err := s.client.Do(req, nil)
	if encryptorAbsent(err) {
		return resp, nil
	}
	return resp, err
}

// connectionsPath is the connections route of the internet node, an intranet node or an L3 VPN. Every other kind is refused:
// an L2 VPN's connections have their own methods, whose filter has other parameter names, so a filter sent to its route under
// these names would not restrict a delete.
func (s *SyntheticNodes) connectionsPath(networkID string, kind ports.SyntheticNodeKind, name string) (string, error) {
	switch kind {
	case ports.SyntheticInternet:
		return s.client.networkSubPath(networkID, "internet-node", "connections")
	case ports.SyntheticIntranet, ports.SyntheticL3VPN:
		collection := map[ports.SyntheticNodeKind]string{ports.SyntheticIntranet: "intranet-nodes", ports.SyntheticL3VPN: "l3-vpns"}[kind]
		segment, err := requiredSegment("synthetic node name", name)
		if err != nil {
			return "", err
		}
		return s.client.networkSubPath(networkID, collection, segment, "connections")
	case ports.SyntheticL2VPN:
		return "", errors.New("forward: L2 VPN connections have their own methods (L2Connections, AddL2Connection, DeleteL2Connections, DeleteAllL2Connections)")
	default:
		return "", errors.New("forward: connections are sent for the internet node, intranet nodes and L3 VPNs only, not kind " + string(kind))
	}
}

func (f syntheticConnectionFilter) query() url.Values {
	query := url.Values{}
	for _, p := range []struct{ name, value string }{
		{"uplinkDevice", f.UplinkDevice}, {"uplinkPort", f.UplinkPort}, {"gatewayDevice", f.GatewayDevice},
		{"gatewayPort", f.GatewayPort}, {"vlan", f.VLAN},
	} {
		if value := strings.TrimSpace(p.value); value != "" {
			query.Set(p.name, value)
		}
	}
	return query
}

type syntheticConnectionFilter ports.SyntheticConnectionFilter

type l2ConnectionFilter ports.L2VPNConnectionFilter

func (f l2ConnectionFilter) query() url.Values {
	query := url.Values{}
	for _, p := range []struct{ name, value string }{{"device", f.Device}, {"port", f.Port}, {"vlan", f.VLAN}} {
		if value := strings.TrimSpace(p.value); value != "" {
			query.Set(p.name, value)
		}
	}
	return query
}

// connections sends one GET or DELETE on a connections route and decodes Forward's {"connections": [...]}.
func connectionsCall[T any](ctx context.Context, c *Client, method, path string, query url.Values, operation string) ([]T, *ports.Response, error) {
	req, err := c.NewRequest(ctx, method, withQuery(path, query), nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, operation)
	result := listResponse[T]{Keys: []string{"connections"}, AllowEmptyObject: true}
	var resp *ports.Response
	if method == http.MethodGet {
		resp, err = c.doRequired(req, &result)
	} else {
		resp, err = c.Do(req, &result)
	}
	if err != nil {
		return nil, resp, err
	}
	return result.Items, resp, nil
}

// Connections returns the selected connections of the internet node, an intranet node or an L3 VPN. Published
// getInternetNodeConnections, getIntranetNodeConnections and getL3VpnConnections.
func (s *SyntheticNodes) Connections(ctx context.Context, networkID string, kind ports.SyntheticNodeKind, name string, filter ports.SyntheticConnectionFilter) ([]ports.SyntheticConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.connectionsPath(networkID, kind, name)
	if err != nil {
		return nil, nil, err
	}
	return connectionsCall[ports.SyntheticConnection](ctx, s.client, http.MethodGet, path, syntheticConnectionFilter(filter).query(), "SyntheticNodes.Connections")
}

// AddConnection adds one connection to the internet node, an intranet node or an L3 VPN. Published addInternetNodeConnection,
// addIntranetNodeConnection and addL3VpnConnection: POST on the connections route (204).
func (s *SyntheticNodes) AddConnection(ctx context.Context, networkID string, kind ports.SyntheticNodeKind, name string, connection ports.SyntheticConnection) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.connectionsPath(networkID, kind, name)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path, connection)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.AddConnection")
	return s.client.Do(req, nil)
}

// DeleteConnections removes the connections filter selects. A filter with no field set is refused: Forward removes every
// connection when no filter is sent, which only DeleteAllConnections asks for. Published deleteInternetNodeConnections,
// deleteIntranetNodeConnections and deleteL3VpnConnections.
func (s *SyntheticNodes) DeleteConnections(ctx context.Context, networkID string, kind ports.SyntheticNodeKind, name string, filter ports.SyntheticConnectionFilter) ([]ports.SyntheticConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.connectionsPath(networkID, kind, name)
	if err != nil {
		return nil, nil, err
	}
	query := syntheticConnectionFilter(filter).query()
	if len(query) == 0 {
		return nil, nil, errors.New("forward: a connection delete with no filter removes EVERY connection; use DeleteAllConnections to mean that")
	}
	return connectionsCall[ports.SyntheticConnection](ctx, s.client, http.MethodDelete, path, query, "SyntheticNodes.DeleteConnections")
}

// DeleteAllConnections removes EVERY connection of the internet node, an intranet node or an L3 VPN: the published delete with
// no filter.
func (s *SyntheticNodes) DeleteAllConnections(ctx context.Context, networkID string, kind ports.SyntheticNodeKind, name string) ([]ports.SyntheticConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.connectionsPath(networkID, kind, name)
	if err != nil {
		return nil, nil, err
	}
	return connectionsCall[ports.SyntheticConnection](ctx, s.client, http.MethodDelete, path, nil, "SyntheticNodes.DeleteAllConnections")
}

func (s *SyntheticNodes) l2ConnectionsPath(networkID, l2VPNName string) (string, error) {
	segment, err := requiredSegment("L2 VPN name", l2VPNName)
	if err != nil {
		return "", err
	}
	return s.client.networkSubPath(networkID, "l2-vpns", segment, "connections")
}

// L2Connections returns the selected connections of an L2 VPN. Published getL2VpnConnections.
func (s *SyntheticNodes) L2Connections(ctx context.Context, networkID, l2VPNName string, filter ports.L2VPNConnectionFilter) ([]ports.L2VPNConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.l2ConnectionsPath(networkID, l2VPNName)
	if err != nil {
		return nil, nil, err
	}
	return connectionsCall[ports.L2VPNConnection](ctx, s.client, http.MethodGet, path, l2ConnectionFilter(filter).query(), "SyntheticNodes.L2Connections")
}

// AddL2Connection adds one connection to an L2 VPN. Published addL2VpnConnection (204).
func (s *SyntheticNodes) AddL2Connection(ctx context.Context, networkID, l2VPNName string, connection ports.L2VPNConnection) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	path, err := s.l2ConnectionsPath(networkID, l2VPNName)
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path, connection)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.AddL2Connection")
	return s.client.Do(req, nil)
}

// DeleteL2Connections removes the connections of an L2 VPN that filter selects; a filter with no field set is refused.
// Published deleteL2VpnConnections.
func (s *SyntheticNodes) DeleteL2Connections(ctx context.Context, networkID, l2VPNName string, filter ports.L2VPNConnectionFilter) ([]ports.L2VPNConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.l2ConnectionsPath(networkID, l2VPNName)
	if err != nil {
		return nil, nil, err
	}
	query := l2ConnectionFilter(filter).query()
	if len(query) == 0 {
		return nil, nil, errors.New("forward: an L2 VPN connection delete with no filter removes EVERY connection; use DeleteAllL2Connections to mean that")
	}
	return connectionsCall[ports.L2VPNConnection](ctx, s.client, http.MethodDelete, path, query, "SyntheticNodes.DeleteL2Connections")
}

// DeleteAllL2Connections removes EVERY connection of an L2 VPN: the published delete with no filter.
func (s *SyntheticNodes) DeleteAllL2Connections(ctx context.Context, networkID, l2VPNName string) ([]ports.L2VPNConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	path, err := s.l2ConnectionsPath(networkID, l2VPNName)
	if err != nil {
		return nil, nil, err
	}
	return connectionsCall[ports.L2VPNConnection](ctx, s.client, http.MethodDelete, path, nil, "SyntheticNodes.DeleteAllL2Connections")
}

// replaceCollection sends one whole-collection PUT with body {key: items}, the empty list when items is empty.
func replaceCollection[T any](ctx context.Context, c *Client, networkID, collection, key string, items []T, operation string) (*ports.Response, error) {
	path, err := c.networkSubPath(networkID, collection)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []T{}
	}
	req, err := c.newJSONRequest(ctx, http.MethodPut, path, map[string][]T{key: items})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, operation)
	return c.Do(req, nil)
}

// ReplaceIntranetNodes REPLACES every intranet node of the network: one not in nodes is removed. Published putIntranetNodes:
// PUT /api/networks/{networkId}/intranet-nodes with {"intranetNodes": [...]} (204).
func (s *SyntheticNodes) ReplaceIntranetNodes(ctx context.Context, networkID string, nodes []ports.IntranetNode, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(nodes), allowEmpty, "intranet node"); err != nil {
		return nil, err
	}
	return replaceCollection(ctx, s.client, networkID, "intranet-nodes", "intranetNodes", nodes, "SyntheticNodes.ReplaceIntranetNodes")
}

// ReplaceL2VPNs REPLACES every L2 VPN of the network: one not in l2VPNs is removed. Published putL2Vpns: PUT
// /api/networks/{networkId}/l2-vpns with {"l2Vpns": [...]} (204).
func (s *SyntheticNodes) ReplaceL2VPNs(ctx context.Context, networkID string, l2VPNs []ports.L2VPN, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(l2VPNs), allowEmpty, "L2 VPN"); err != nil {
		return nil, err
	}
	return replaceCollection(ctx, s.client, networkID, "l2-vpns", "l2Vpns", l2VPNs, "SyntheticNodes.ReplaceL2VPNs")
}

// PutL2VPN adds an L2 VPN or replaces the whole one of that name, connections included. Published putL2Vpn: PUT
// /api/networks/{networkId}/l2-vpns/{l2VpnName} (204). An L2 VPN with no name takes the path's.
func (s *SyntheticNodes) PutL2VPN(ctx context.Context, networkID, name string, l2VPN ports.L2VPN) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	segment, err := requiredSegment("L2 VPN name", name)
	if err != nil {
		return nil, err
	}
	path, err := s.client.networkSubPath(networkID, "l2-vpns", segment)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(l2VPN.Name) == "" {
		l2VPN.Name = strings.TrimSpace(name)
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, l2VPN)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.PutL2VPN")
	return s.client.Do(req, nil)
}

// ReplaceL3VPNs REPLACES every L3 VPN of the network: one not in l3VPNs is removed. Published putL3Vpns: PUT
// /api/networks/{networkId}/l3-vpns with {"l3Vpns": [...]} (204).
func (s *SyntheticNodes) ReplaceL3VPNs(ctx context.Context, networkID string, l3VPNs []ports.L3VPN, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(l3VPNs), allowEmpty, "L3 VPN"); err != nil {
		return nil, err
	}
	return replaceCollection(ctx, s.client, networkID, "l3-vpns", "l3Vpns", l3VPNs, "SyntheticNodes.ReplaceL3VPNs")
}
