package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// SecretStores manages the org's secret stores (HashiCorp Vault KV2, which OpenBao also speaks) and tests the secrets a network's
// credentials refer to. Preview, 26.12 and later: appserver SecretStoreController, NewHashiCorpVaultKv2, HashiCorpVaultKv2Patch,
// VaultAuth and the New*/…Patch login records, read at Forward source 062a33c (the 26.12.0-10 build). The 26.11 builds do not map
// these routes, so they answer ErrEndpointNotServed.
//
// Reads need VIEW_SECRET_STORES (a network read, VIEW_DEVICE_CREDENTIALS). Writes and tests need MANAGE_SECRET_STORES and the org
// property SECRET_STORE_INTEGRATION (default true on 26.12, configurable on premises). Secrets are write-only: Forward answers with
// secret ids, never values, and nothing here prints a request body in an error.
type SecretStores service

const (
	secretStoresPath     = "/api/secret-stores"
	secretStoreTestsPath = "/api/secret-store-tests"
)

func (s *SecretStores) gate() error {
	if err := (*service)(s).failClosed(); err != nil {
		return err
	}
	return s.client.requireCapability(ports.CapabilitySecretStores)
}

func secretStoreID(id string) (string, error) {
	if id = strings.TrimSpace(id); id == "" {
		return "", errors.New("forward: a secret store id is required")
	}
	return url.PathEscape(id), nil
}

func hashiCorpQuery(extra ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	q.Set("type", ports.SecretStoreTypeHashiCorp)
	return "?" + q.Encode()
}

// List returns the org's stores and the HashiCorp type's switch.
func (s *SecretStores) List(ctx context.Context, withUsage bool) (*ports.SecretStoreList, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	path := secretStoresPath
	if withUsage {
		path += "?with=usage"
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStoreList)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.List"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Get returns one store. An unknown id answers 404.
func (s *SecretStores) Get(ctx context.Context, id string, withUsage bool) (*ports.SecretStore, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	seg, err := secretStoreID(id)
	if err != nil {
		return nil, nil, err
	}
	path := secretStoresPath + "/" + seg
	if withUsage {
		path += "?with=usage"
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStore)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.Get"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// SetEnabled switches the whole HashiCorp type on or off, without changing each store's own switch.
func (s *SecretStores) SetEnabled(ctx context.Context, enabled bool) (*ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, secretStoresPath+hashiCorpQuery(), map[string]bool{"enabled": enabled})
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "SecretStores.SetEnabled"), nil)
}

// Create saves a store and returns it as Forward stored it.
func (s *SecretStores) Create(ctx context.Context, input ports.NewSecretStore) (*ports.SecretStore, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, secretStoresPath+hashiCorpQuery(), input)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStore)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.Create"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Update changes part of a saved store.
func (s *SecretStores) Update(ctx context.Context, id string, patch ports.SecretStorePatch) (*ports.SecretStore, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	seg, err := secretStoreID(id)
	if err != nil {
		return nil, nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPatch, secretStoresPath+"/"+seg+hashiCorpQuery(), patch)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStore)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.Update"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Delete removes a store. Credentials that refer to it stop resolving.
func (s *SecretStores) Delete(ctx context.Context, id string) (*ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, err
	}
	seg, err := secretStoreID(id)
	if err != nil {
		return nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, secretStoresPath+"/"+seg, nil)
	if err != nil {
		return nil, err
	}
	return s.sendObservedNoBody(markOperation(req, "SecretStores.Delete"), nil)
}

// Test starts a connectivity test of a store that is not saved, from every collector or the listed ones. Poll the collector tasks for
// each result.
func (s *SecretStores) Test(ctx context.Context, input ports.SecretStoreConnectivityTest) (*ports.SecretStoreTestResponse, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, secretStoreTestsPath+hashiCorpQuery(), input)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStoreTestResponse)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.Test"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// TestSaved starts a connectivity test of a saved store. A patch tests that store with those unsaved edits and records nothing on it; a
// nil patch tests the store as saved and records the results on it.
func (s *SecretStores) TestSaved(ctx context.Context, id string, patch *ports.SecretStorePatch) (*ports.SecretStoreTestResponse, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	seg, err := secretStoreID(id)
	if err != nil {
		return nil, nil, err
	}
	path := secretStoresPath + "/" + seg + hashiCorpQuery("action", "test")
	var req *http.Request
	if patch != nil {
		if err := patch.Validate(); err != nil {
			return nil, nil, err
		}
		req, err = s.client.newJSONRequest(ctx, http.MethodPost, path, patch)
	} else {
		// The route consumes JSON and the body is optional: send none, with the content type, so the results are recorded.
		req, err = s.client.NewRequest(ctx, http.MethodPost, path, nil)
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretStoreTestResponse)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.TestSaved"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// NetworkStores returns the stores a network's credentials can refer to.
func (s *SecretStores) NetworkStores(ctx context.Context, networkID string) ([]ports.NetworkSecretStore, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	path, err := s.client.networkSubPath(networkID, "secret-stores")
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}
	var out struct {
		SecretStores []ports.NetworkSecretStore `json:"secretStores"`
	}
	resp, err := s.sendObserved(markOperation(req, "SecretStores.NetworkStores"), &out)
	if err != nil {
		return nil, resp, err
	}
	return out.SecretStores, resp, nil
}

// TestFetch reads one secret through a store from the network's collector (or a named one) and reports whether it was fetched. A fetch
// that fails answers 200 with an error message, which is the result; err is for a request that did not run.
func (s *SecretStores) TestFetch(ctx context.Context, networkID, id string, input ports.SecretFetchTest) (*ports.SecretFetchResult, *ports.Response, error) {
	if err := s.gate(); err != nil {
		return nil, nil, err
	}
	seg, err := secretStoreID(id)
	if err != nil {
		return nil, nil, err
	}
	if err := input.Validate(); err != nil {
		return nil, nil, err
	}
	base, err := s.client.networkSubPath(networkID, "secret-stores")
	if err != nil {
		return nil, nil, err
	}
	req, err := s.client.newJSONRequest(ctx, http.MethodPost, base+"/"+seg+hashiCorpQuery("action", "test-fetch"), input)
	if err != nil {
		return nil, nil, err
	}
	out := new(ports.SecretFetchResult)
	resp, err := s.sendObserved(markOperation(req, "SecretStores.TestFetch"), out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// sendObserved sends the request and, on success, records that this build serves the routes.
func (s *SecretStores) sendObserved(req *http.Request, out any) (*ports.Response, error) {
	resp, err := s.client.doRequired(req, out)
	if err == nil {
		s.client.observeCapability(ports.CapabilitySecretStores)
	}
	return resp, err
}

func (s *SecretStores) sendObservedNoBody(req *http.Request, out any) (*ports.Response, error) {
	resp, err := s.client.Do(req, out)
	if err == nil {
		s.client.observeCapability(ports.CapabilitySecretStores)
	}
	return resp, err
}
