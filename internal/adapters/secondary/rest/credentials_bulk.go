package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/forwardnetworks/forward-go-sdk/ports"
)

// The bulk credential creates Forward publishes for 26.11 (credentials.yaml), both as PATCH. Verified against Forward's
// published API files and source, not against a live Forward.

// createMany sends one PATCH of a JSON list of credentials and decodes the list Forward answers.
func createMany[In, Out any](ctx context.Context, c *Client, networkID, collection string, credentials []In, check func(In) error, operation string) ([]Out, *ports.Response, error) {
	if len(credentials) == 0 {
		return nil, nil, errors.New("forward: at least one credential is required")
	}
	for i, credential := range credentials {
		if err := check(credential); err != nil {
			return nil, nil, fmt.Errorf("forward: credential %d: %w", i, err)
		}
	}
	path, err := c.networkSubPath(networkID, collection)
	if err != nil {
		return nil, nil, err
	}
	req, err := c.newJSONRequest(ctx, http.MethodPatch, path, credentials)
	if err != nil {
		return nil, nil, err
	}
	req = markOperation(req, operation)
	var out []Out
	resp, err := c.doRequired(req, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateCLIMany creates CLI credentials in one request. Published createCliCredentials: PATCH
// /api/networks/{networkId}/cli-credentials with a JSON list; Forward answers the stored credentials in order.
func (s *Credentials) CreateCLIMany(ctx context.Context, networkID string, credentials []ports.CLICredentialRequest) ([]ports.StoredCLICredential, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	return createMany[ports.CLICredentialRequest, ports.StoredCLICredential](ctx, s.client, networkID, "cli-credentials", credentials,
		func(c ports.CLICredentialRequest) error { return validateCredential(c.Type, c.Name, c.Password) }, "Credentials.CreateCLIMany")
}

// CreateHTTPMany creates HTTP credentials in one request. Published createHttpCredentials: PATCH
// /api/networks/{networkId}/http-credentials with a JSON list; Forward answers the stored credentials in order.
func (s *Credentials) CreateHTTPMany(ctx context.Context, networkID string, credentials []ports.HTTPCredentialRequest) ([]ports.StoredHTTPCredential, *ports.Response, error) {
	if err := (*service)(s).failClosed(); err != nil {
		return nil, nil, err
	}
	return createMany[ports.HTTPCredentialRequest, ports.StoredHTTPCredential](ctx, s.client, networkID, "http-credentials", credentials,
		func(c ports.HTTPCredentialRequest) error { return validateCredential(c.Type, c.Name, c.Password) }, "Credentials.CreateHTTPMany")
}
