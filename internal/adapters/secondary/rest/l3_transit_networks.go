package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// L3 transit networks, verified against L3TransitNetworkController at the primary pin 46993a8f8c9 (not mapped at the
// stable pin 6bc6d4fbb06, not in either pin's published API files), not against a live Forward.

func (s *SyntheticNodes) l3TransitPath(networkID string) (string, error) {
	return s.client.networkSubPath(networkID, "l3-transit-networks")
}

func (s *SyntheticNodes) l3TransitNodePath(networkID, name string, rest ...string) (string, error) {
	base, err := s.l3TransitPath(networkID)
	if err != nil {
		return "", err
	}
	segment, err := requiredSegment("L3 transit network name", name)
	if err != nil {
		return "", err
	}
	return strings.Join(append([]string{base, segment}, rest...), "/"), nil
}

// ListL3TransitNetworks returns the network's L3 transit networks. Preview.
func (s *SyntheticNodes) ListL3TransitNetworks(ctx context.Context, networkID string) ([]ports.L3TransitNetwork, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	path, err := s.l3TransitPath(networkID)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.ListL3TransitNetworks")
	result := listResponse[ports.L3TransitNetwork]{Keys: []string{"l3TransitNetworks"}}
	resp, err := s.client.doRequired(req, &result)
	if err != nil {
		return nil, resp, err
	}
	s.client.observeCapability(ports.CapabilityL3TransitNetworks)
	return result.Items, resp, nil
}

// ReplaceL3TransitNetworks REPLACES every L3 transit network of the network. Preview.
func (s *SyntheticNodes) ReplaceL3TransitNetworks(ctx context.Context, networkID string, networks []ports.L3TransitNetwork, allowEmpty bool) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, err
	}
	if err := refuseEmptyReplacement(len(networks), allowEmpty, "L3 transit network"); err != nil {
		return nil, err
	}
	sent := make([]ports.L3TransitNetwork, len(networks))
	for i, network := range networks {
		sent[i] = l3TransitBody(network)
	}
	return replaceCollection(ctx, s.client, networkID, "l3-transit-networks", "l3TransitNetworks", sent, "SyntheticNodes.ReplaceL3TransitNetworks")
}

// l3TransitBody is a network as it is sent: queryResult is Forward's to compute, and connections may not be null.
func l3TransitBody(network ports.L3TransitNetwork) ports.L3TransitNetwork {
	network.QueryResult = nil
	if network.Connections == nil {
		network.Connections = []ports.SyntheticConnection{}
	}
	return network
}

// GetL3TransitNetwork returns one network, or (nil, nil) when it does not exist. Preview.
func (s *SyntheticNodes) GetL3TransitNetwork(ctx context.Context, networkID, name string) (*ports.L3TransitNetwork, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.GetL3TransitNetwork")
	out := new(ports.L3TransitNetwork)
	resp, err := s.client.doRequired(req, out)
	if ports.IsGone(err) && !errors.Is(err, ports.ErrNetworkNotFound) {
		return nil, resp, nil
	}
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// PutL3TransitNetwork creates or replaces one network. Preview.
func (s *SyntheticNodes) PutL3TransitNetwork(ctx context.Context, networkID, name string, network ports.L3TransitNetwork) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name)
	if err != nil {
		return nil, err
	}
	if network.Name == "" {
		network.Name = strings.TrimSpace(name)
	}
	if network.Name != strings.TrimSpace(name) {
		return nil, errors.New("forward: the L3 transit network's name differs from the name in the path")
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPut, path, l3TransitBody(network))
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.PutL3TransitNetwork")
	return s.client.Do(req, nil)
}

// PatchL3TransitNetwork changes the set fields of one network. Preview.
func (s *SyntheticNodes) PatchL3TransitNetwork(ctx context.Context, networkID, name string, patch ports.L3TransitNetworkPatch) (*ports.L3TransitNetwork, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name)
	if err != nil {
		return nil, nil, err
	}
	body := map[string]any{}
	if patch.CanReceiveTraffic != nil {
		body["canReceiveTraffic"] = *patch.CanReceiveTraffic
	}
	if patch.Connections != nil {
		connections := *patch.Connections
		if connections == nil {
			connections = []ports.SyntheticConnection{}
		}
		body["connections"] = connections
	}
	if patch.QueryID != nil {
		var queryID any // an explicit null removes the query
		if value := strings.TrimSpace(*patch.QueryID); value != "" {
			queryID = value
		}
		body["queryId"] = queryID
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path, body)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.PatchL3TransitNetwork")
	out := new(ports.L3TransitNetwork)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// DeleteL3TransitNetwork removes one network. Preview.
func (s *SyntheticNodes) DeleteL3TransitNetwork(ctx context.Context, networkID, name string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.DeleteL3TransitNetwork")
	resp, err := s.client.Do(req, nil)
	if ports.IsGone(err) && !errors.Is(err, ports.ErrNetworkNotFound) {
		return resp, nil
	}
	return resp, err
}

// L3TransitConnections returns the connections of one network that match filter. Preview.
func (s *SyntheticNodes) L3TransitConnections(ctx context.Context, networkID, name string, filter ports.SyntheticConnectionFilter) ([]ports.SyntheticConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name, "connections")
	if err != nil {
		return nil, nil, err
	}
	return connectionsCall[ports.SyntheticConnection](ctx, s.client, http.MethodGet, path, syntheticConnectionFilter(filter).query(), "SyntheticNodes.L3TransitConnections")
}

// AddL3TransitConnection adds one connection to a network. Preview.
func (s *SyntheticNodes) AddL3TransitConnection(ctx context.Context, networkID, name string, connection ports.SyntheticConnection) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name, "connections")
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, path, connection)
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "SyntheticNodes.AddL3TransitConnection")
	return s.client.Do(req, nil)
}

// DeleteL3TransitConnections removes the connections filter selects. Preview.
func (s *SyntheticNodes) DeleteL3TransitConnections(ctx context.Context, networkID, name string, filter ports.SyntheticConnectionFilter, allowAll bool) ([]ports.SyntheticConnection, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	path, err := s.l3TransitNodePath(networkID, name, "connections")
	if err != nil {
		return nil, nil, err
	}
	query := syntheticConnectionFilter(filter).query()
	if len(query) == 0 && !allowAll {
		return nil, nil, errors.New("forward: a connection delete with no filter removes EVERY connection; pass allowAll to mean that")
	}
	return connectionsCall[ports.SyntheticConnection](ctx, s.client, http.MethodDelete, path, query, "SyntheticNodes.DeleteL3TransitConnections")
}

// BackdateL3TransitNetworks applies the current L3 transit networks from snapshotID onward. Preview.
func (s *SyntheticNodes) BackdateL3TransitNetworks(ctx context.Context, networkID, snapshotID string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, err
	}
	path, err := s.l3TransitPath(networkID)
	if err != nil {
		return nil, err
	}
	return backdate(ctx, s.client, path, "action", snapshotID, "SyntheticNodes.BackdateL3TransitNetworks")
}

// ComputeL3TransitQuery is a dry run of a query for an L3 transit network. Preview.
func (s *SyntheticNodes) ComputeL3TransitQuery(ctx context.Context, networkID, queryID string) (*ports.SyntheticConnectionsResult, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	if err := s.client.requireCapability(ports.CapabilityL3TransitNetworks); err != nil {
		return nil, nil, err
	}
	if queryID = strings.TrimSpace(queryID); queryID == "" {
		return nil, nil, errors.New("forward: NQE query ID is required")
	}
	path, err := s.l3TransitPath(networkID)
	if err != nil {
		return nil, nil, err
	}
	query := url.Values{"action": []string{"computeNqeBasedConnections"}, "queryId": []string{queryID}}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "SyntheticNodes.ComputeL3TransitQuery")
	out := new(ports.SyntheticConnectionsResult)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}
