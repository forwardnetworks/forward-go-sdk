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

// The single-endpoint read, the typed create and the bulk writes of network endpoints Forward publishes for 26.11
// (network-endpoints.yaml). Verified against Forward's published API files and source, not against a live Forward.

// Get returns one network endpoint, with the optional expansions with names. Published getNetworkEndpoint: GET
// /api/networks/{networkId}/endpoints/{endpointName}, one with parameter per expansion.
func (s *Endpoints) Get(ctx context.Context, networkID, name string, with ...string) (*ports.NetworkEndpoint, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	segment, err := requiredSegment("endpoint name", name)
	if err != nil {
		return nil, nil, err
	}
	path, err := s.networkPath(networkID, "/endpoints/"+segment)
	if err != nil {
		return nil, nil, err
	}
	query := url.Values{}
	for _, value := range with {
		if value = strings.TrimSpace(value); value != "" {
			query.Add("with", value)
		}
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, withQuery(path, query), nil)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "Endpoints.Get")
	out := new(ports.NetworkEndpoint)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// newEndpointBody keeps only the fields of the endpoint's type (NewCliNetworkEndpoint, NewHttpNetworkEndpoint,
// NewSnmpNetworkEndpoint), so a field another type has is never sent.
func newEndpointBody(endpoint ports.NewNetworkEndpoint) (ports.NewNetworkEndpoint, error) {
	endpoint.Type = strings.ToUpper(strings.TrimSpace(endpoint.Type))
	switch endpoint.Type {
	case "CLI":
		endpoint.DisableSSLValidation = nil
	case "HTTP":
		endpoint.Protocol, endpoint.JumpServerID = "", ""
		endpoint.FullCollectionLog, endpoint.LargeRTT = nil, nil
	case "SNMP":
		endpoint.Protocol, endpoint.JumpServerID = "", ""
		endpoint.LargeRTT, endpoint.DisableSSLValidation = nil, nil
	default:
		return endpoint, fmt.Errorf("forward: endpoint type must be CLI, HTTP or SNMP, not %q", endpoint.Type)
	}
	if strings.TrimSpace(endpoint.Name) == "" || strings.TrimSpace(endpoint.Host) == "" {
		return endpoint, errors.New("forward: an endpoint needs a name and a host")
	}
	return endpoint, nil
}

// Create adds one network endpoint and returns it as stored. Published createCliNetworkEndpoint, createHttpNetworkEndpoint and
// createSnmpNetworkEndpoint: POST /api/networks/{networkId}/endpoints?type=CLI, HTTP or SNMP.
func (s *Endpoints) Create(ctx context.Context, networkID string, endpoint ports.NewNetworkEndpoint) (*ports.NetworkEndpoint, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	body, err := newEndpointBody(endpoint)
	if err != nil {
		return nil, nil, err
	}
	path, err := s.networkPath(networkID, "/endpoints")
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, withQuery(path, url.Values{"type": []string{body.Type}}), body)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, "Endpoints.Create")
	out := new(ports.NetworkEndpoint)
	resp, err := s.client.doRequired(req, out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// PatchMany applies ONE update to every named network endpoint. Published patchNetworkEndpoints: PATCH
// /api/networks/{networkId}/endpoints with {"names": [...], "update": ...} (204).
func (s *Endpoints) PatchMany(ctx context.Context, networkID string, names []string, update ports.NetworkEndpointsPatch) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	names, err := requiredNames("endpoint name", names)
	if err != nil {
		return nil, err
	}
	path, err := s.networkPath(networkID, "/endpoints")
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, path, struct {
		Names  []string                    `json:"names"`
		Update ports.NetworkEndpointsPatch `json:"update"`
	}{names, update})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Endpoints.PatchMany")
	return s.client.Do(req, nil)
}

// DeleteMany DELETES the named network endpoints; an empty list or an empty name is refused. Published deleteNetworkEndpoints:
// POST /api/networks/{networkId}/endpoints?action=deleteBatch with {"names": [...]} (204).
func (s *Endpoints) DeleteMany(ctx context.Context, networkID string, names []string) (*ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, err
	}
	names, err := requiredNames("endpoint name", names)
	if err != nil {
		return nil, err
	}
	path, err := s.networkPath(networkID, "/endpoints")
	if err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, withQuery(path, url.Values{"action": []string{"deleteBatch"}}), map[string][]string{"names": names})
	if err != nil {
		return nil, err
	}
	req = markOperation(req, "Endpoints.DeleteMany")
	return s.client.Do(req, nil)
}
