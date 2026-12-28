package usecases

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
)

// SecretStores manages the org's secret stores (HashiCorp Vault KV2; OpenBao speaks the same API) and tests the secrets a network's
// credentials refer to. It adds three composites to the port: Enabled and RequireEnabled read the type's switch, Ensure makes one
// store exist as described, and ReplaceAuth renews a store's login.
//
// Preview, 26.12 and later: appserver SecretStoreController, read at Forward source 062a33c; the 26.11 builds answer
// ErrEndpointNotServed through every call.
type SecretStores struct {
	ports.SecretStores
	session      Session
	capabilities ports.Capabilities // the profile that says whether this build serves the routes
}

// unsupported is the error for a build the configured profile lists the secret store routes as unsupported on, before any request.
func (s *SecretStores) unsupported(profile domain.CapabilityProfile) error {
	return &ports.UnsupportedCapabilityError{Capability: ports.CapabilitySecretStores, Track: profile.Track, Build: profile.Build}
}

// failClosed returns the session's *ports.UnavailableError on a client from NewUnavailable, so each use case fails closed
// before any argument check. It is nil-safe: a nil SecretStores reaches its own nil check.
func (s *SecretStores) failClosed() error {
	if s == nil || s.session == nil {
		return nil
	}
	return s.session.Unavailable()
}

// Enabled reports whether the HashiCorp store type is switched on in the org. ErrEndpointNotServed means this Forward has no secret
// stores at all, which is a different answer from false.
func (s *SecretStores) Enabled(ctx context.Context) (bool, error) {
	if err := s.failClosed(); err != nil {
		return false, err
	}
	if s != nil && s.capabilities != nil {
		if profile := s.capabilities.Profile(); profile.Features[domain.CapabilitySecretStores] == domain.CapabilityUnsupported {
			return false, s.unsupported(profile)
		}
	}
	list, _, err := s.SecretStores.List(ctx, false)
	if err != nil {
		return false, err
	}
	return list.Enabled, nil
}

// RequireEnabled returns ports.ErrSecretStoresDisabled when the type is switched off, so a caller can tell "served, but off" from
// "not served" (ErrEndpointNotServed) and from a refusal.
func (s *SecretStores) RequireEnabled(ctx context.Context) error {
	if s != nil && s.capabilities != nil {
		if profile := s.capabilities.Profile(); profile.Features[domain.CapabilitySecretStores] == domain.CapabilityUnsupported {
			return s.unsupported(profile)
		}
	}
	on, err := s.Enabled(ctx)
	if err != nil {
		return err
	}
	if !on {
		return ports.ErrSecretStoresDisabled
	}
	return nil
}

// SecretStoreSpec is the store Ensure makes exist. It leaves out DisableSSLValidation on purpose: a store made here always verifies
// the certificate (use Create for the other choice). Exactly one of AllowedForAllNetworks and AllowedForNetworkIDs is set.
type SecretStoreSpec struct {
	// Name finds the store in the org.
	Name string
	// URL must be https.
	URL            string
	Namespace      string
	TimeoutSeconds *int
	// Enabled is the store's own switch: nil sends true when creating and leaves a stored store alone.
	Enabled               *bool
	AllowedForAllNetworks bool
	AllowedForNetworkIDs  []string
	// Auth is sent only when the store is created. Forward never gives a secret back, so Ensure cannot compare one; renew a login with
	// ReplaceAuth.
	Auth ports.VaultAuth
}

// EnsureResult says what Ensure did.
type EnsureResult struct {
	Store *ports.SecretStore
	// Created is true when the store did not exist.
	Created bool
	// Changed is true when Ensure created the store or patched it.
	Changed bool
	// LoginChecked is always false: Ensure never compares or resends a stored login.
	LoginChecked bool
	// TypeEnabled is the HashiCorp type's switch, read in the same call. Ensure never changes it; use SetEnabled.
	TypeEnabled bool
}

// Ensure makes the store named spec.Name exist as described and changes nothing else. It finds the store by name, creates it when it
// is missing, and patches only the fields that differ; a second call with the same spec sends no write. Two stores of the name are
// ports.ErrSecretStoreAmbiguous. A create that loses a race to another caller reads the store again and carries on with it.
// It never switches the HashiCorp type on.
func (s *SecretStores) Ensure(ctx context.Context, spec SecretStoreSpec) (*EnsureResult, error) {
	if err := s.failClosed(); err != nil {
		return nil, err
	}
	if s == nil || s.SecretStores == nil {
		return nil, domain.NilServiceError("secret stores")
	}
	if s != nil && s.capabilities != nil {
		if profile := s.capabilities.Profile(); profile.Features[domain.CapabilitySecretStores] == domain.CapabilityUnsupported {
			return nil, s.unsupported(profile)
		}
	}
	input := ports.NewSecretStore{
		Name:                  spec.Name,
		Enabled:               spec.Enabled == nil || *spec.Enabled,
		URL:                   spec.URL,
		Namespace:             spec.Namespace,
		Auth:                  spec.Auth,
		TimeoutSeconds:        spec.TimeoutSeconds,
		AllowedForAllNetworks: spec.AllowedForAllNetworks,
		AllowedForNetworkIDs:  spec.AllowedForNetworkIDs,
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	list, _, err := s.SecretStores.List(ctx, false)
	if err != nil {
		return nil, err
	}
	found, err := storeByName(list.Stores, spec.Name)
	if err != nil {
		return nil, err
	}
	result := &EnsureResult{TypeEnabled: list.Enabled}
	if found == nil {
		created, _, createErr := s.SecretStores.Create(ctx, input)
		if createErr == nil {
			result.Store, result.Created, result.Changed = created, true, true
			return result, nil
		}
		// Another caller may have created it between our read and our write.
		again, _, listErr := s.SecretStores.List(ctx, false)
		if listErr != nil {
			return nil, createErr
		}
		if found, err = storeByName(again.Stores, spec.Name); err != nil || found == nil {
			return nil, createErr
		}
		result.TypeEnabled = again.Enabled
	}
	patch, changed := storePatch(*found, spec)
	result.Store = found
	if !changed {
		return result, nil
	}
	updated, _, err := s.SecretStores.Update(ctx, found.ID, patch)
	if err != nil {
		return nil, err
	}
	result.Store, result.Changed = updated, true
	return result, nil
}

// storeByName returns the one store of that name, nil when none, ErrSecretStoreAmbiguous when two.
func storeByName(stores []ports.SecretStore, name string) (*ports.SecretStore, error) {
	var found *ports.SecretStore
	for i := range stores {
		if stores[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("%w: %q", ports.ErrSecretStoreAmbiguous, name)
		}
		found = &stores[i]
	}
	return found, nil
}

// storePatch is the patch that brings a stored store to the spec, and whether it is empty. The login is never in it.
func storePatch(stored ports.SecretStore, spec SecretStoreSpec) (ports.SecretStorePatch, bool) {
	var p ports.SecretStorePatch
	changed := false
	if stored.URL != spec.URL {
		p.URL, changed = &spec.URL, true
	}
	if stored.Namespace != spec.Namespace {
		ns := spec.Namespace
		p.Namespace, changed = &ns, true
	}
	if !sameInt(stored.TimeoutSeconds, spec.TimeoutSeconds) && spec.TimeoutSeconds != nil {
		p.TimeoutSeconds, changed = spec.TimeoutSeconds, true
	}
	if spec.Enabled != nil && stored.Enabled != *spec.Enabled {
		p.Enabled, changed = spec.Enabled, true
	}
	switch {
	case spec.AllowedForAllNetworks && !stored.AllowedForAllNetworks:
		all := true
		p.AllowedForAllNetworks, changed = &all, true
	case !spec.AllowedForAllNetworks && (stored.AllowedForAllNetworks || !sameSet(stored.AllowedForNetworkIDs, spec.AllowedForNetworkIDs)):
		ids := append([]string(nil), spec.AllowedForNetworkIDs...)
		p.AllowedForNetworkIDs, changed = &ids, true
	}
	return p, changed
}

func sameInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// ReplaceAuth gives a store a new login, for example a renewed AppRole secret id. A login of another type replaces the stored one and
// so must carry every field of that type.
func (s *SecretStores) ReplaceAuth(ctx context.Context, id string, auth ports.VaultAuth) (*ports.SecretStore, error) {
	if err := s.failClosed(); err != nil {
		return nil, err
	}
	if s == nil || s.SecretStores == nil {
		return nil, domain.NilServiceError("secret stores")
	}
	if err := auth.Validate(); err != nil {
		return nil, err
	}
	if s != nil && s.capabilities != nil {
		if profile := s.capabilities.Profile(); profile.Features[domain.CapabilitySecretStores] == domain.CapabilityUnsupported {
			return nil, s.unsupported(profile)
		}
	}
	store, _, err := s.SecretStores.Update(ctx, id, ports.SecretStorePatch{Auth: &auth})
	if err != nil {
		return nil, err
	}
	return store, nil
}

// LogValue keeps the login's secrets out of logs: log/slog's JSON handler would otherwise marshal the Secret fields as they are.
func (s SecretStoreSpec) LogValue() slog.Value {
	type plain SecretStoreSpec
	return slog.StringValue(fmt.Sprintf("%+v", plain(s)))
}
