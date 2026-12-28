package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

// Secret stores: an external store that credential fields can point at instead of holding a value. HashiCorp Vault KV version 2 is the
// only type (type=HASHICORP); OpenBao speaks the same API. Preview, 26.12 and later: appserver SecretStoreController, NewHashiCorpVaultKv2,
// HashiCorpVaultKv2Patch, VaultAuth, HashiCorpVaultKv2Secret.yaml and OrgProperty.SECRET_STORE_INTEGRATION, read at Forward source 062a33c
// (the 26.12.0-10 build). The 26.11 builds do not map these routes.
//
// Every secret a caller sends (a secret id, a token, a certificate bundle) is write-only: Forward never gives one back, and this package
// never prints one.

// SecretStoreTypeHashiCorp is the type query parameter and the type field of a HashiCorp Vault store.
const SecretStoreTypeHashiCorp = "HASHICORP"

// Secret is a write-only value: a Vault secret id, token, certificate bundle or passphrase. It marshals to its value, because that is
// what the request carries, and prints as a placeholder in every other way, including %v, %+v, %#v and %q, so a log line or an error
// that formats a struct holding one shows no value.
type Secret string

const redactedSecret = "[redacted]"

// String hides the value.
func (Secret) String() string { return redactedSecret }

// GoString hides the value for %#v.
func (Secret) GoString() string { return redactedSecret }

// Format hides the value for every verb.
func (s Secret) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(redactedSecret)) }

// LogValue hides the value from log/slog: the JSON handler would otherwise marshal the string as it is.
func (Secret) LogValue() slog.Value { return slog.StringValue(redactedSecret) }

// Reveal returns the value, for the one place that sends it. Nothing else should call it.
func (s Secret) Reveal() string { return string(s) }

// VaultAuthType is how Forward logs in to Vault. There is no Kubernetes login.
type VaultAuthType string

const (
	// VaultAuthAppRole logs in with a role id and a secret id (the AppRole method).
	VaultAuthAppRole VaultAuthType = "APP_ROLE"
	// VaultAuthCertificate logs in with a client certificate bundle (the cert method).
	VaultAuthCertificate VaultAuthType = "CERTIFICATE"
	// VaultAuthToken logs in with a token, which Forward uses as it is.
	VaultAuthToken VaultAuthType = "TOKEN"
)

// VaultAuth is the login of a store in a request, with its secrets. Build it with AppRoleAuth, CertificateAuth or TokenAuth. Only the
// fields of its Type are sent.
type VaultAuth struct {
	Type VaultAuthType `json:"type"`
	// AppRole.
	RoleID   string `json:"roleId,omitempty"`
	SecretID Secret `json:"secretId,omitempty"`
	// MountPath is the auth method's mount, for AppRole and certificate logins. Empty uses Vault's default (approle, cert).
	MountPath string `json:"mountPath,omitempty"`
	// Certificate: a PEM bundle holding the certificate and its private key, the passphrase only when that key is encrypted, and an
	// optional named role.
	CertBundle       Secret `json:"certBundle,omitempty"`
	BundlePassphrase Secret `json:"bundlePassphrase,omitempty"`
	Role             string `json:"role,omitempty"`
	// Token.
	Token Secret `json:"token,omitempty"`
}

// AppRoleAuth is an AppRole login.
func AppRoleAuth(roleID string, secretID Secret, mountPath string) VaultAuth {
	return VaultAuth{Type: VaultAuthAppRole, RoleID: roleID, SecretID: secretID, MountPath: mountPath}
}

// CertificateAuth is a client-certificate login.
func CertificateAuth(bundle, passphrase Secret, mountPath, role string) VaultAuth {
	return VaultAuth{Type: VaultAuthCertificate, CertBundle: bundle, BundlePassphrase: passphrase, MountPath: mountPath, Role: role}
}

// TokenAuth is a token login.
func TokenAuth(token Secret) VaultAuth { return VaultAuth{Type: VaultAuthToken, Token: token} }

// Validate refuses a login Forward would: a missing type, a field of another type, or a missing required field. Messages name the field,
// never a value.
func (a VaultAuth) Validate() error {
	switch a.Type {
	case VaultAuthAppRole:
		if strings.TrimSpace(a.RoleID) == "" {
			return errors.New("forward: an AppRole login needs a roleId")
		}
		if a.SecretID == "" {
			return errors.New("forward: an AppRole login needs a secretId")
		}
		if a.CertBundle != "" || a.BundlePassphrase != "" || a.Role != "" || a.Token != "" {
			return errors.New("forward: an AppRole login takes only roleId, secretId and mountPath")
		}
	case VaultAuthCertificate:
		if a.CertBundle == "" {
			return errors.New("forward: a certificate login needs a certBundle")
		}
		if a.RoleID != "" || a.SecretID != "" || a.Token != "" {
			return errors.New("forward: a certificate login takes only certBundle, bundlePassphrase, mountPath and role")
		}
	case VaultAuthToken:
		if a.Token == "" {
			return errors.New("forward: a token login needs a token")
		}
		if a.RoleID != "" || a.SecretID != "" || a.MountPath != "" || a.CertBundle != "" || a.BundlePassphrase != "" || a.Role != "" {
			return errors.New("forward: a token login takes only the token")
		}
	case "":
		return errors.New("forward: a store login needs a type (APP_ROLE, CERTIFICATE or TOKEN)")
	default:
		return fmt.Errorf("forward: %q is not a store login type (APP_ROLE, CERTIFICATE or TOKEN)", string(a.Type))
	}
	return nil
}

// String names the login's type and non-secret fields only.
func (a VaultAuth) String() string {
	switch a.Type {
	case VaultAuthAppRole:
		return fmt.Sprintf("VaultAuth{APP_ROLE roleId=%s mountPath=%s secretId=%s}", a.RoleID, a.MountPath, redactedSecret)
	case VaultAuthCertificate:
		return fmt.Sprintf("VaultAuth{CERTIFICATE mountPath=%s role=%s certBundle=%s}", a.MountPath, a.Role, redactedSecret)
	default:
		return fmt.Sprintf("VaultAuth{%s}", string(a.Type))
	}
}

// StoredVaultAuth is a login as Forward returns it: each secret is an opaque id, never the value.
type StoredVaultAuth struct {
	Type               VaultAuthType `json:"type"`
	RoleID             string        `json:"roleId,omitempty"`
	SecretID           string        `json:"secretId,omitempty"`
	MountPath          string        `json:"mountPath,omitempty"`
	CertBundleID       string        `json:"certBundle,omitempty"`
	BundlePassphraseID string        `json:"bundlePassphrase,omitempty"`
	Role               string        `json:"role,omitempty"`
	TokenID            string        `json:"token,omitempty"`
}

// SecretStoreTestStatus is one collector's result of a connectivity test.
type SecretStoreTestStatus string

const (
	SecretStoreTestInProgress           SecretStoreTestStatus = "IN_PROGRESS"
	SecretStoreTestSucceeded            SecretStoreTestStatus = "SUCCEEDED"
	SecretStoreTestFailed               SecretStoreTestStatus = "FAILED"
	SecretStoreTestCollectorOffline     SecretStoreTestStatus = "COLLECTOR_OFFLINE"
	SecretStoreTestCollectorUnsupported SecretStoreTestStatus = "COLLECTOR_UNSUPPORTED"
)

// SecretStoreTestResult is one collector's latest connectivity test of a saved store.
type SecretStoreTestResult struct {
	CollectorID Identifier            `json:"collectorId"`
	Status      SecretStoreTestStatus `json:"status"`
	// Error is Forward's message for a FAILED test; empty otherwise.
	Error    string `json:"error,omitempty"`
	TestedAt string `json:"testedAt,omitempty"`
	TaskID   string `json:"taskId,omitempty"`
}

// SecretStoreNetworkUsage is a network whose credentials refer to a store, with how many of each credential type.
type SecretStoreNetworkUsage struct {
	NetworkID        string            `json:"networkId"`
	CredentialCounts []json.RawMessage `json:"credentialCounts,omitempty"`
}

// SecretStore is a saved store as Forward returns it.
type SecretStore struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	// Enabled is this store's own switch, apart from the whole-type switch SecretStoreList.Enabled.
	Enabled              bool            `json:"enabled"`
	URL                  string          `json:"url"`
	DisableSSLValidation bool            `json:"disableSslValidation"`
	Namespace            string          `json:"namespace,omitempty"`
	Auth                 StoredVaultAuth `json:"auth"`
	TimeoutSeconds       *int            `json:"timeoutSeconds,omitempty"`
	// AllowedForAllNetworks is true for a store every network may use; otherwise AllowedForNetworkIDs lists the networks.
	AllowedForAllNetworks bool     `json:"allowedForAllNetworks,omitempty"`
	AllowedForNetworkIDs  []string `json:"allowedForNetworkIds,omitempty"`
	CreatedByID           string   `json:"createdById,omitempty"`
	CreatedAt             string   `json:"createdAt,omitempty"`
	UpdatedByID           string   `json:"updatedById,omitempty"`
	UpdatedAt             string   `json:"updatedAt,omitempty"`
	// TestResults is empty until a test of the store's current connection finishes.
	TestResults []SecretStoreTestResult `json:"testResults,omitempty"`
	// Usages is set only when requested with WithUsage.
	Usages []SecretStoreNetworkUsage `json:"usages,omitempty"`
}

// SecretStoreList is an org's stores of every type, and the switch for the HashiCorp type.
type SecretStoreList struct {
	// Enabled is the HashiCorp type's switch: when false the stores do not serve credentials, whatever each store's own Enabled says.
	Enabled bool
	Stores  []SecretStore
}

// UnmarshalJSON reads {"hashicorp":{"enabled":..., "stores":[...]}}.
func (l *SecretStoreList) UnmarshalJSON(data []byte) error {
	var raw struct {
		HashiCorp *struct {
			Enabled bool          `json:"enabled"`
			Stores  []SecretStore `json:"stores"`
		} `json:"hashicorp"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*l = SecretStoreList{}
	if raw.HashiCorp != nil {
		l.Enabled, l.Stores = raw.HashiCorp.Enabled, raw.HashiCorp.Stores
	}
	return nil
}

// NewSecretStore is the create body (NewHashiCorpVaultKv2). Exactly one of AllowedForAllNetworks and AllowedForNetworkIDs is set.
type NewSecretStore struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	// URL must be https.
	URL string `json:"url"`
	// DisableSSLValidation turns certificate checks off for this store. It is a choice of the caller and is never defaulted on.
	DisableSSLValidation bool      `json:"disableSslValidation"`
	Namespace            string    `json:"namespace,omitempty"`
	Auth                 VaultAuth `json:"auth"`
	TimeoutSeconds       *int      `json:"timeoutSeconds,omitempty"`
	// AllowedForAllNetworks is sent as given; with AllowedForNetworkIDs set it must be false, and Forward then takes the list.
	AllowedForAllNetworks bool     `json:"allowedForAllNetworks"`
	AllowedForNetworkIDs  []string `json:"allowedForNetworkIds,omitempty"`
	// ParentTestTaskID carries a persistent connectivity-test task id already run for this store.
	ParentTestTaskID string `json:"parentTestTaskId,omitempty"`
}

// MarshalJSON sends allowedForNetworkIds only when the store is not for all networks, because Forward reads a null as "all not set".
func (n NewSecretStore) MarshalJSON() ([]byte, error) {
	type plain NewSecretStore
	p := plain(n)
	if n.AllowedForAllNetworks {
		p.AllowedForNetworkIDs = nil
	} else if p.AllowedForNetworkIDs == nil {
		p.AllowedForNetworkIDs = []string{}
	}
	return json.Marshal(p)
}

// Validate refuses what Forward refuses, before the request.
func (n NewSecretStore) Validate() error {
	if strings.TrimSpace(n.Name) == "" {
		return errors.New("forward: a secret store needs a name")
	}
	if err := validateStoreURL(n.URL); err != nil {
		return err
	}
	if n.TimeoutSeconds != nil && *n.TimeoutSeconds <= 0 {
		return errors.New("forward: timeoutSeconds must be positive")
	}
	if n.AllowedForAllNetworks == (len(n.AllowedForNetworkIDs) > 0) {
		return errors.New("forward: set exactly one of allowedForAllNetworks and allowedForNetworkIds")
	}
	return n.Auth.Validate()
}

func validateStoreURL(raw string) error {
	// Parsed by hand: this package takes no net/url. An https scheme followed by a host is all Forward's own check asks for.
	trimmed := strings.TrimSpace(raw)
	rest := ""
	if len(trimmed) > len("https://") && strings.EqualFold(trimmed[:len("https://")], "https://") {
		rest = trimmed[len("https://"):]
	}
	if host, _, _ := strings.Cut(rest, "/"); host == "" || strings.ContainsAny(host, " \t\n") || strings.HasPrefix(host, ":") {
		return errors.New("forward: a secret store url must be an https URL with a host")
	}
	return nil
}

// SecretStorePatch changes part of a saved store; a nil field is left alone. Auth replaces the login: a patch of another type replaces
// the stored one and so must carry every required field of that type. An AppRole patch with a new RoleID needs a new SecretID.
// AllowedForAllNetworks can only be set to true, and not together with AllowedForNetworkIDs.
type SecretStorePatch struct {
	Name                  *string    `json:"name,omitempty"`
	Enabled               *bool      `json:"enabled,omitempty"`
	URL                   *string    `json:"url,omitempty"`
	DisableSSLValidation  *bool      `json:"disableSslValidation,omitempty"`
	Namespace             *string    `json:"namespace,omitempty"`
	Auth                  *VaultAuth `json:"auth,omitempty"`
	TimeoutSeconds        *int       `json:"timeoutSeconds,omitempty"`
	AllowedForAllNetworks *bool      `json:"allowedForAllNetworks,omitempty"`
	AllowedForNetworkIDs  *[]string  `json:"allowedForNetworkIds,omitempty"`
}

// Validate refuses what Forward refuses, before the request.
func (p SecretStorePatch) Validate() error {
	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		return errors.New("forward: a secret store needs a name")
	}
	if p.URL != nil {
		if err := validateStoreURL(*p.URL); err != nil {
			return err
		}
	}
	if p.TimeoutSeconds != nil && *p.TimeoutSeconds <= 0 {
		return errors.New("forward: timeoutSeconds must be positive")
	}
	if p.AllowedForAllNetworks != nil && !*p.AllowedForAllNetworks {
		return errors.New("forward: allowedForAllNetworks can only be set to true; set allowedForNetworkIds to narrow a store")
	}
	if p.AllowedForAllNetworks != nil && p.AllowedForNetworkIDs != nil {
		return errors.New("forward: allowedForAllNetworks and allowedForNetworkIds are mutually exclusive")
	}
	if p.Auth != nil {
		return p.Auth.Validate()
	}
	return nil
}

// SecretStoreConnectivityTest is an unsaved store to test, from every collector (CollectorIDs empty) or the listed ones.
type SecretStoreConnectivityTest struct {
	Name                 string    `json:"name,omitempty"`
	URL                  string    `json:"url"`
	DisableSSLValidation bool      `json:"disableSslValidation"`
	Namespace            string    `json:"namespace,omitempty"`
	Auth                 VaultAuth `json:"auth"`
	TimeoutSeconds       *int      `json:"timeoutSeconds,omitempty"`
	CollectorIDs         []string  `json:"collectorIds,omitempty"`
}

// Validate refuses what Forward refuses, before the request.
func (t SecretStoreConnectivityTest) Validate() error {
	if err := validateStoreURL(t.URL); err != nil {
		return err
	}
	if t.TimeoutSeconds != nil && *t.TimeoutSeconds <= 0 {
		return errors.New("forward: timeoutSeconds must be positive")
	}
	return t.Auth.Validate()
}

// SecretStoreTestTask is one collector's test, started.
type SecretStoreTestTask struct {
	CollectorID Identifier            `json:"collectorId"`
	Status      SecretStoreTestStatus `json:"status"`
	// TaskID is empty when no task was sent, for example to an offline collector.
	TaskID string `json:"taskId,omitempty"`
}

// SecretStoreTestResponse is a started connectivity test: one task per collector under ParentTaskID.
type SecretStoreTestResponse struct {
	ParentTaskID   string                `json:"parentTaskId"`
	CollectorTests []SecretStoreTestTask `json:"collectorTests"`
}

// NetworkSecretStore is a store a network's credentials can refer to.
type NetworkSecretStore struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// SecretRef points a credential's password or SSH key at a secret in a store, in place of the value. It holds no secret, only where to
// find one. Path is the API path Forward wants, "<mount>/data/<secret path>" (for example kv/data/netlab/nos/eos); the SDK adds nothing
// to it.
type SecretRef struct {
	SecretStoreID string
	Path          string
	Key           string
}

// Validate refuses a reference Forward would refuse.
func (r SecretRef) Validate() error {
	if strings.TrimSpace(r.SecretStoreID) == "" {
		return errors.New("forward: a secret reference needs a secretStoreId")
	}
	if strings.TrimSpace(r.Path) == "" {
		return errors.New("forward: a secret reference needs a path")
	}
	if strings.TrimSpace(r.Key) == "" {
		return errors.New("forward: a secret reference needs a key")
	}
	return nil
}

// MarshalJSON is HashiCorpVaultKv2Secret.yaml.
func (r SecretRef) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type          string `json:"type"`
		SecretStoreID string `json:"secretStoreId"`
		Path          string `json:"path"`
		Key           string `json:"key"`
	}{SecretStoreTypeHashiCorp, r.SecretStoreID, r.Path, r.Key})
}

// SecretFetchTest is a request to read one secret through a store, from a network's collector (CollectorID empty) or a named one.
type SecretFetchTest struct {
	CollectorID string `json:"collectorId,omitempty"`
	Path        string `json:"path"`
	Key         string `json:"key"`
}

// Validate refuses what Forward refuses, before the request.
func (t SecretFetchTest) Validate() error {
	if strings.TrimSpace(t.Path) == "" || strings.TrimSpace(t.Key) == "" {
		return errors.New("forward: a test fetch needs a path and a key")
	}
	return nil
}

// SecretFetchResult is the answer to a test fetch. A failed fetch is a result, not an error: Error is Forward's message, which never
// holds the secret. Empty Error means the secret was fetched; its value is not returned.
type SecretFetchResult struct {
	Error string `json:"error,omitempty"`
}

// Fetched reports whether the secret was fetched.
func (r SecretFetchResult) Fetched() bool { return r.Error == "" }

// slog resolves LogValuer only on an attribute's own value, not on a field inside a struct that its JSON handler marshals, so each
// struct that holds a Secret says how to log itself: with %+v, which prints every Secret as [redacted].

// LogValue keeps the login's secrets out of logs.
func (a VaultAuth) LogValue() slog.Value {
	type plain VaultAuth
	return slog.StringValue(fmt.Sprintf("%+v", plain(a)))
}

// LogValue keeps the login's secrets out of logs.
func (n NewSecretStore) LogValue() slog.Value {
	type plain NewSecretStore
	return slog.StringValue(fmt.Sprintf("%+v", plain(n)))
}

// LogValue keeps the login's secrets out of logs.
func (p SecretStorePatch) LogValue() slog.Value {
	type plain SecretStorePatch
	return slog.StringValue(fmt.Sprintf("%+v", plain(p)))
}

// LogValue keeps the login's secrets out of logs.
func (t SecretStoreConnectivityTest) LogValue() slog.Value {
	type plain SecretStoreConnectivityTest
	return slog.StringValue(fmt.Sprintf("%+v", plain(t)))
}
