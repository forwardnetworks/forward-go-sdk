package forward

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/forwardnetworks/forward-go-sdk/v26/domain"
	"github.com/forwardnetworks/forward-go-sdk/v26/ports"
	"github.com/forwardnetworks/forward-go-sdk/v26/usecases"
)

// These tests pin the wire shapes of SecretStoreController (Forward 26.12, source 062a33c): the type=HASHICORP query on every write and
// test, the action= query that tells the POSTs on one path apart, a login that is write-only, and credentials whose password is a
// reference to a secret in a store.

const testSecretID = "s3cr3t-id-must-never-print"

type ssReq struct {
	method, path, query string
	body                map[string]any
}

// recordSecretStores answers each request from handle(request) and records it.
func recordSecretStores(t *testing.T, handle func(r ssReq) (int, string)) (*Client, *[]ssReq) {
	t.Helper()
	var mu sync.Mutex
	var seen []ssReq
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		req := ssReq{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery}
		_ = json.Unmarshal(b, &req.body)
		mu.Lock()
		seen = append(seen, req)
		mu.Unlock()
		status, body := handle(req)
		if body == "" {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	return c, &seen
}

const storeJSON = `{"id":"7","name":"openbao","type":"HASHICORP","enabled":true,"url":"https://openbao.openbao.svc:8200","disableSslValidation":false,` +
	`"auth":{"type":"APP_ROLE","roleId":"r1","secretId":"41"},"allowedForAllNetworks":true,"createdById":"u1","createdAt":"2026-12-27T00:00:00Z"}`

func appRoleSpec() usecases.SecretStoreSpec {
	return usecases.SecretStoreSpec{
		Name: "openbao", URL: "https://openbao.openbao.svc:8200", AllowedForAllNetworks: true,
		Auth: ports.AppRoleAuth("r1", ports.Secret(testSecretID), ""),
	}
}

func TestSecretStoresCreateSendsForwardsShape(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusCreated, storeJSON })
	got, _, err := c.SecretStores.Create(context.Background(), ports.NewSecretStore{
		Name: "openbao", Enabled: true, URL: "https://openbao.openbao.svc:8200", AllowedForAllNetworks: true,
		Auth: ports.AppRoleAuth("r1", ports.Secret(testSecretID), "approle"),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID != "7" || got.Auth.SecretID != "41" || !got.AllowedForAllNetworks {
		t.Fatalf("decoded store = %+v", got)
	}
	r := (*seen)[0]
	if r.method != "POST" || r.path != "/api/secret-stores" || r.query != "type=HASHICORP" {
		t.Fatalf("request = %s %s?%s", r.method, r.path, r.query)
	}
	auth, _ := r.body["auth"].(map[string]any)
	if auth["type"] != "APP_ROLE" || auth["roleId"] != "r1" || auth["secretId"] != testSecretID || auth["mountPath"] != "approle" {
		t.Fatalf("auth sent = %v", auth)
	}
	if r.body["allowedForAllNetworks"] != true {
		t.Fatalf("allowedForAllNetworks = %v", r.body["allowedForAllNetworks"])
	}
	if _, has := r.body["allowedForNetworkIds"]; has {
		t.Fatalf("a store for all networks must not send allowedForNetworkIds (Forward needs exactly one): %v", r.body)
	}
	if r.body["disableSslValidation"] != false {
		t.Fatalf("certificate checks must default on: %v", r.body["disableSslValidation"])
	}
}

func TestSecretStoresCreateForSpecificNetworksSendsTheListOnly(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusCreated, storeJSON })
	_, _, err := c.SecretStores.Create(context.Background(), ports.NewSecretStore{
		Name: "n", Enabled: true, URL: "https://v:8200", AllowedForNetworkIDs: []string{"n1", "n2"},
		Auth: ports.TokenAuth(ports.Secret(testSecretID)),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	b := (*seen)[0].body
	if b["allowedForAllNetworks"] != false {
		t.Fatalf("allowedForAllNetworks = %v, want false", b["allowedForAllNetworks"])
	}
	if ids, _ := b["allowedForNetworkIds"].([]any); len(ids) != 2 {
		t.Fatalf("allowedForNetworkIds = %v", b["allowedForNetworkIds"])
	}
}

// Forward refuses these, so the SDK refuses them before any request and names no value.
func TestSecretStoresRefuseWhatForwardRefusesBeforeTheRequest(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusCreated, storeJSON })
	good := ports.NewSecretStore{Name: "n", URL: "https://v:8200", AllowedForAllNetworks: true, Auth: ports.AppRoleAuth("r", ports.Secret(testSecretID), "")}
	cases := map[string]func(n *ports.NewSecretStore){
		"http url":               func(n *ports.NewSecretStore) { n.URL = "http://v:8200" },
		"no host":                func(n *ports.NewSecretStore) { n.URL = "https://" },
		"no name":                func(n *ports.NewSecretStore) { n.Name = " " },
		"neither network choice": func(n *ports.NewSecretStore) { n.AllowedForAllNetworks = false },
		"both network choices":   func(n *ports.NewSecretStore) { n.AllowedForNetworkIDs = []string{"n1"} },
		"approle without role":   func(n *ports.NewSecretStore) { n.Auth = ports.AppRoleAuth("", ports.Secret(testSecretID), "") },
		"approle without secret": func(n *ports.NewSecretStore) { n.Auth = ports.AppRoleAuth("r", "", "") },
		"token with a role id": func(n *ports.NewSecretStore) {
			n.Auth = ports.VaultAuth{Type: ports.VaultAuthToken, Token: "t", RoleID: "r"}
		},
		"cert without a bundle": func(n *ports.NewSecretStore) { n.Auth = ports.CertificateAuth("", "", "", "") },
		"no login type":         func(n *ports.NewSecretStore) { n.Auth = ports.VaultAuth{} },
		"non-positive timeout":  func(n *ports.NewSecretStore) { zero := 0; n.TimeoutSeconds = &zero },
	}
	for name, mutate := range cases {
		in := good
		mutate(&in)
		_, _, err := c.SecretStores.Create(context.Background(), in)
		if err == nil {
			t.Errorf("%s: want an error", name)
			continue
		}
		if strings.Contains(err.Error(), testSecretID) {
			t.Errorf("%s: the error names a secret: %v", name, err)
		}
	}
	if len(*seen) != 0 {
		t.Fatalf("a refused store must send nothing, sent %d requests", len(*seen))
	}
}

func TestSecretStoresNeverPrintASecret(t *testing.T) {
	in := ports.NewSecretStore{Name: "n", URL: "https://v:8200", AllowedForAllNetworks: true,
		Auth: ports.CertificateAuth(ports.Secret(testSecretID), ports.Secret(testSecretID), "", "")}
	patch := ports.SecretStorePatch{Auth: &in.Auth}
	for _, v := range []any{in, &in, in.Auth, patch, ports.Secret(testSecretID), []ports.Secret{testSecretID}, map[string]ports.Secret{"k": testSecretID}} {
		for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d"} {
			if out := fmt.Sprintf(format, v); strings.Contains(out, testSecretID) {
				t.Errorf("%s of %T prints a secret: %s", format, v, out)
			}
		}
	}
}

func TestSecretStoresListReadsTheTypeSwitchAndStores(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) {
		return http.StatusOK, `{"hashicorp":{"enabled":false,"stores":[` + storeJSON + `]}}`
	})
	list, _, err := c.SecretStores.List(context.Background(), true)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list.Enabled || len(list.Stores) != 1 || list.Stores[0].Name != "openbao" {
		t.Fatalf("list = %+v", list)
	}
	if r := (*seen)[0]; r.path != "/api/secret-stores" || r.query != "with=usage" {
		t.Fatalf("request = %s?%s", r.path, r.query)
	}
	if on, err := c.SecretStores.Enabled(context.Background()); err != nil || on {
		t.Fatalf("Enabled = %v, %v; want false, nil", on, err)
	}
	// Served but switched off is its own error, and is not "not served".
	err = c.SecretStores.RequireEnabled(context.Background())
	if !errors.Is(err, ports.ErrSecretStoresDisabled) || errors.Is(err, ports.ErrEndpointNotServed) {
		t.Fatalf("RequireEnabled = %v", err)
	}
}

func TestSecretStoresSetEnabledPatchesTheTypeWithNoStoreID(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusNoContent, "" })
	if _, err := c.SecretStores.SetEnabled(context.Background(), true); err != nil {
		t.Fatalf("SetEnabled: %v", err)
	}
	r := (*seen)[0]
	if r.method != "PATCH" || r.path != "/api/secret-stores" || r.query != "type=HASHICORP" || r.body["enabled"] != true {
		t.Fatalf("request = %+v", r)
	}
}

// A build that does not map the routes (every 26.11) answers Spring's "No endpoint" 404, which must read as "no such feature".
func TestSecretStoresOnABuildWithoutThemAreNotServed(t *testing.T) {
	c, _ := recordSecretStores(t, func(r ssReq) (int, string) {
		return http.StatusNotFound, `{"message":"No endpoint ` + r.method + ` ` + r.path + `.","error":"Not Found","status":404}`
	})
	_, err := c.SecretStores.Enabled(context.Background())
	if !errors.Is(err, ports.ErrEndpointNotServed) {
		t.Fatalf("Enabled on a build without the routes = %v, want ErrEndpointNotServed", err)
	}
	if errors.Is(err, ports.ErrSecretStoresDisabled) {
		t.Fatalf("not served must not read as switched off")
	}
}

func TestSecretStoresEnsureCreatesOnceAndThenChangesNothing(t *testing.T) {
	var stored string
	c, seen := recordSecretStores(t, func(r ssReq) (int, string) {
		switch {
		case r.method == "GET":
			if stored == "" {
				return http.StatusOK, `{"hashicorp":{"enabled":false,"stores":[]}}`
			}
			return http.StatusOK, `{"hashicorp":{"enabled":false,"stores":[` + stored + `]}}`
		case r.method == "POST":
			stored = storeJSON
			return http.StatusCreated, storeJSON
		}
		return http.StatusBadRequest, ""
	})
	first, err := c.SecretStores.Ensure(context.Background(), appRoleSpec())
	if err != nil || !first.Created || !first.Changed || first.LoginChecked || first.TypeEnabled {
		t.Fatalf("first Ensure = %+v, %v", first, err)
	}
	writes := 0
	for _, r := range *seen {
		if r.method != "GET" {
			writes++
		}
	}
	second, err := c.SecretStores.Ensure(context.Background(), appRoleSpec())
	if err != nil || second.Created || second.Changed {
		t.Fatalf("second Ensure = %+v, %v", second, err)
	}
	after := 0
	for _, r := range *seen {
		if r.method != "GET" {
			after++
		}
	}
	if writes != 1 || after != 1 {
		t.Fatalf("writes after the first call = %d, after the second = %d; want 1 and 1", writes, after)
	}
	// Ensure never switches the type on: no PATCH of /api/secret-stores itself.
	for _, r := range *seen {
		if r.method == "PATCH" {
			t.Fatalf("Ensure sent a PATCH: %+v", r)
		}
	}
}

func TestSecretStoresEnsurePatchesOnlyWhatDiffersAndNeverTheLogin(t *testing.T) {
	c, seen := recordSecretStores(t, func(r ssReq) (int, string) {
		if r.method == "GET" {
			return http.StatusOK, `{"hashicorp":{"enabled":true,"stores":[` + storeJSON + `]}}`
		}
		return http.StatusOK, storeJSON
	})
	spec := appRoleSpec()
	spec.URL = "https://openbao.other:8200"
	spec.AllowedForAllNetworks, spec.AllowedForNetworkIDs = false, []string{"n9"}
	res, err := c.SecretStores.Ensure(context.Background(), spec)
	if err != nil || res.Created || !res.Changed || !res.TypeEnabled {
		t.Fatalf("Ensure = %+v, %v", res, err)
	}
	var patch ssReq
	for _, r := range *seen {
		if r.method == "PATCH" {
			patch = r
		}
	}
	if patch.path != "/api/secret-stores/7" || patch.query != "type=HASHICORP" {
		t.Fatalf("patch = %+v", patch)
	}
	if patch.body["url"] != "https://openbao.other:8200" {
		t.Fatalf("patch url = %v", patch.body["url"])
	}
	if _, has := patch.body["auth"]; has {
		t.Fatalf("Ensure must not resend the login: %v", patch.body)
	}
	if _, has := patch.body["name"]; has {
		t.Fatalf("an unchanged name must not be patched: %v", patch.body)
	}
}

func TestSecretStoresEnsureRefusesTwoStoresOfOneName(t *testing.T) {
	c, _ := recordSecretStores(t, func(ssReq) (int, string) {
		return http.StatusOK, `{"hashicorp":{"enabled":true,"stores":[` + storeJSON + `,` + storeJSON + `]}}`
	})
	_, err := c.SecretStores.Ensure(context.Background(), appRoleSpec())
	if !errors.Is(err, ports.ErrSecretStoreAmbiguous) {
		t.Fatalf("Ensure = %v, want ErrSecretStoreAmbiguous", err)
	}
}

// Two callers at once: the loser's create is refused, it reads the store again, finds the winner's and does not fail.
func TestSecretStoresEnsureSurvivesLosingACreateRace(t *testing.T) {
	var mu sync.Mutex
	lists := 0
	c, _ := recordSecretStores(t, func(r ssReq) (int, string) {
		mu.Lock()
		defer mu.Unlock()
		if r.method == "GET" {
			lists++
			if lists == 1 {
				return http.StatusOK, `{"hashicorp":{"enabled":true,"stores":[]}}`
			}
			return http.StatusOK, `{"hashicorp":{"enabled":true,"stores":[` + storeJSON + `]}}`
		}
		return http.StatusConflict, `{"message":"A secret store named openbao already exists"}`
	})
	res, err := c.SecretStores.Ensure(context.Background(), appRoleSpec())
	if err != nil {
		t.Fatalf("Ensure after losing the race: %v", err)
	}
	if res.Created || res.Store == nil || res.Store.ID != "7" {
		t.Fatalf("Ensure = %+v", res)
	}
}

func TestSecretStoresReplaceAuthSendsOnlyTheLogin(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusOK, storeJSON })
	_, err := c.SecretStores.ReplaceAuth(context.Background(), "7", ports.AppRoleAuth("r1", ports.Secret("new-secret-id"), ""))
	if err != nil {
		t.Fatalf("ReplaceAuth: %v", err)
	}
	r := (*seen)[0]
	if r.method != "PATCH" || r.path != "/api/secret-stores/7" || len(r.body) != 1 {
		t.Fatalf("request = %+v", r)
	}
	if auth, _ := r.body["auth"].(map[string]any); auth["secretId"] != "new-secret-id" || auth["type"] != "APP_ROLE" {
		t.Fatalf("auth = %v", auth)
	}
}

func TestSecretStoresTestFetchIsAResultNotAnError(t *testing.T) {
	reply := `{"error":"permission denied"}`
	c, seen := recordSecretStores(t, func(ssReq) (int, string) { return http.StatusOK, reply })
	res, _, err := c.SecretStores.TestFetch(context.Background(), "n1", "7", ports.SecretFetchTest{Path: "kv/data/netlab/nos/eos", Key: "password"})
	if err != nil {
		t.Fatalf("a failed fetch is a result, got error %v", err)
	}
	if res.Fetched() || res.Error != "permission denied" {
		t.Fatalf("result = %+v", res)
	}
	r := (*seen)[0]
	if r.method != "POST" || r.path != "/api/networks/n1/secret-stores/7" || r.query != "action=test-fetch&type=HASHICORP" {
		t.Fatalf("request = %s %s?%s", r.method, r.path, r.query)
	}
	if r.body["path"] != "kv/data/netlab/nos/eos" || r.body["key"] != "password" {
		t.Fatalf("body = %v", r.body)
	}
	reply = `{}`
	if res, _, err = c.SecretStores.TestFetch(context.Background(), "n1", "7", ports.SecretFetchTest{Path: "p", Key: "k"}); err != nil || !res.Fetched() {
		t.Fatalf("a fetched secret: %+v, %v", res, err)
	}
}

func TestSecretStoresTestSavedWithNoPatchSendsNoBody(t *testing.T) {
	c, seen := recordSecretStores(t, func(ssReq) (int, string) {
		return http.StatusAccepted, `{"parentTaskId":"P1","collectorTests":[{"collectorId":"3","status":"SUCCEEDED","taskId":"P2"}]}`
	})
	res, _, err := c.SecretStores.TestSaved(context.Background(), "7", nil)
	if err != nil || res.ParentTaskID != "P1" || len(res.CollectorTests) != 1 || res.CollectorTests[0].Status != ports.SecretStoreTestSucceeded {
		t.Fatalf("TestSaved = %+v, %v", res, err)
	}
	r := (*seen)[0]
	if r.method != "POST" || r.path != "/api/secret-stores/7" || r.query != "action=test&type=HASHICORP" || r.body != nil {
		t.Fatalf("request = %+v", r)
	}
}

func TestSecretStoresNetworkStoresAndDeleteAndGet(t *testing.T) {
	c, seen := recordSecretStores(t, func(r ssReq) (int, string) {
		switch {
		case r.method == "DELETE":
			return http.StatusNoContent, ""
		case r.path == "/api/networks/n1/secret-stores":
			return http.StatusOK, `{"secretStores":[{"id":"7","name":"openbao","type":"HASHICORP"}]}`
		}
		return http.StatusOK, storeJSON
	})
	ctx := context.Background()
	stores, _, err := c.SecretStores.NetworkStores(ctx, "n1")
	if err != nil || len(stores) != 1 || stores[0].ID != "7" {
		t.Fatalf("NetworkStores = %+v, %v", stores, err)
	}
	if _, _, err := c.SecretStores.Get(ctx, "7", false); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if _, err := c.SecretStores.Delete(ctx, "7"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := c.SecretStores.Delete(ctx, " "); err == nil {
		t.Fatal("an empty id must be refused")
	}
	last := (*seen)[len(*seen)-1]
	if last.method != "DELETE" || last.path != "/api/secret-stores/7" || last.query != "" {
		t.Fatalf("delete request = %+v", last)
	}
}

// A credential's password can point at a secret in a store: the request carries the reference object and no string.
func TestCredentialsCreateWithAPasswordReference(t *testing.T) {
	var body map[string]any
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c1","type":"LOGIN","name":"eos","username":"admin","password":{"type":"HASHICORP","secretStoreId":"7","path":"kv/data/netlab/nos/eos","key":"password"}}`))
	})
	got, _, err := c.Credentials.CreateCLI(context.Background(), "n1", ports.CLICredentialRequest{
		Name: "eos", Username: "admin",
		PasswordRef: &ports.SecretRef{SecretStoreID: "7", Path: "kv/data/netlab/nos/eos", Key: "password"},
	})
	if err != nil {
		t.Fatalf("CreateCLI: %v", err)
	}
	pw, _ := body["password"].(map[string]any)
	if pw["type"] != "HASHICORP" || pw["secretStoreId"] != "7" || pw["path"] != "kv/data/netlab/nos/eos" || pw["key"] != "password" {
		t.Fatalf("password sent = %v", body["password"])
	}
	if got.PasswordRef == nil || got.PasswordRef.Path != "kv/data/netlab/nos/eos" || got.PasswordID != "" {
		t.Fatalf("decoded credential = %+v", got)
	}
}

func TestCredentialsStillDecodeAPasswordIDAndSendAStringPassword(t *testing.T) {
	var body map[string]any
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c1","type":"LOGIN","name":"x","username":"u","password":"PW-9"}`))
	})
	got, _, err := c.Credentials.CreateHTTP(context.Background(), "n1", ports.HTTPCredentialRequest{Name: "x", Username: "u", Password: "hunter2"})
	if err != nil {
		t.Fatalf("CreateHTTP: %v", err)
	}
	if body["password"] != "hunter2" || got.PasswordID != "PW-9" || got.PasswordRef != nil {
		t.Fatalf("sent %v, decoded %+v", body["password"], got)
	}
}

func TestCredentialsRefuseAPasswordGivenBothWays(t *testing.T) {
	calls := 0
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	ref := &ports.SecretRef{SecretStoreID: "7", Path: "p", Key: "k"}
	if _, _, err := c.Credentials.CreateCLI(context.Background(), "n1", ports.CLICredentialRequest{Name: "x", Password: "a", PasswordRef: ref}); err == nil {
		t.Error("CLI with both a password and a reference must be refused")
	}
	if _, _, err := c.Credentials.CreateHTTP(context.Background(), "n1", ports.HTTPCredentialRequest{Name: "x", Password: "a", PasswordRef: ref}); err == nil {
		t.Error("HTTP with both a password and a reference must be refused")
	}
	if _, _, err := c.Credentials.CreateHTTP(context.Background(), "n1", ports.HTTPCredentialRequest{Name: "x", PasswordRef: &ports.SecretRef{SecretStoreID: "7"}}); err == nil {
		t.Error("a reference with no path or key must be refused")
	}
	if calls != 0 {
		t.Fatalf("a refused credential must send nothing, sent %d", calls)
	}
}

func TestCredentialsSSHKeyCredentialTakesAKeyOrAReferenceAndNoPassword(t *testing.T) {
	var body map[string]any
	c := acClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = nil
		_ = json.Unmarshal(b, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"c2","type":"SSH_KEY","name":"k","username":"u","sshKey":{"type":"HASHICORP","secretStoreId":"7","path":"kv/data/k","key":"key"},"sshCert":"cert-line"}`))
	})
	ref := &ports.SecretRef{SecretStoreID: "7", Path: "kv/data/k", Key: "key"}
	got, _, err := c.Credentials.CreateCLI(context.Background(), "n1", ports.CLICredentialRequest{Type: "SSH_KEY", Name: "k", Username: "u", SSHKeyRef: ref, SSHCert: "cert-line"})
	if err != nil {
		t.Fatalf("CreateCLI: %v", err)
	}
	if _, has := body["password"]; has {
		t.Fatalf("an SSH_KEY credential takes no password: %v", body)
	}
	if k, _ := body["sshKey"].(map[string]any); k["secretStoreId"] != "7" || body["sshCert"] != "cert-line" {
		t.Fatalf("body = %v", body)
	}
	if got.SSHKeyRef == nil || got.SSHKeyRef.Key != "key" || got.SSHCert != "cert-line" {
		t.Fatalf("decoded = %+v", got)
	}
	if _, _, err := c.Credentials.CreateCLI(context.Background(), "n1", ports.CLICredentialRequest{Type: "SSH_KEY", Name: "k", Username: "u", Password: "x", SSHKeyRef: ref}); err == nil {
		t.Error("an SSH_KEY credential with a password must be refused")
	}
	if _, _, err := c.Credentials.CreateCLI(context.Background(), "n1", ports.CLICredentialRequest{Name: "k", Username: "u", Password: "x", SSHKeyRef: ref}); err == nil {
		t.Error("an SSH key on a LOGIN credential must be refused")
	}
}

// Ensure is a use case over two routes, so the one-symbol-one-request properties (tests/dualbuild S13) leave it out and this test
// states its own: with the default retry policy it sends one GET, then one POST for a missing store, and no more; a "not served"
// answer to the read ends it after that one request; an explicit unsupported profile sends nothing.
func TestSecretStoresEnsureRequestsAndBlocking(t *testing.T) {
	run := func(profile domain.CapabilityProfile, handle func(ssReq) (int, string)) (error, []ssReq) {
		var mu sync.Mutex
		var seen []ssReq
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			seen = append(seen, ssReq{method: r.Method, path: r.URL.Path})
			mu.Unlock()
			status, body := handle(ssReq{method: r.Method, path: r.URL.Path})
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(server.Close)
		c, err := NewClient(Config{HTTPClient: privateHTTPClient(), BaseURL: server.URL, Username: "u", Password: "p",
			Capabilities: profile, Retry: DefaultRetryPolicy()})
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, err = c.SecretStores.Ensure(context.Background(), appRoleSpec())
		mu.Lock()
		defer mu.Unlock()
		return err, append([]ssReq(nil), seen...)
	}
	paths := func(seen []ssReq) string {
		var out []string
		for _, r := range seen {
			out = append(out, r.method+" "+r.path)
		}
		return strings.Join(out, ", ")
	}

	_, seen := run(domain.CapabilityProfile{}, func(r ssReq) (int, string) {
		if r.method == "GET" {
			return http.StatusOK, `{"hashicorp":{"enabled":false,"stores":[]}}`
		}
		return http.StatusCreated, storeJSON
	})
	if got := paths(seen); got != "GET /api/secret-stores, POST /api/secret-stores" {
		t.Errorf("a missing store sent %q, want one GET then one POST", got)
	}

	err, seen := run(domain.CapabilityProfile{}, func(r ssReq) (int, string) {
		return http.StatusNotFound, `{"httpMethod":"` + r.method + `","message":"No endpoint ` + r.method + ` ` + r.path + `."}`
	})
	if !errors.Is(err, ports.ErrEndpointNotServed) || len(seen) != 1 {
		t.Errorf("not served: err %v, sent %q; want ErrEndpointNotServed after exactly one request", err, paths(seen))
	}

	err, seen = run(domain.CapabilityProfile{Features: map[domain.Capability]domain.CapabilitySupport{
		domain.CapabilitySecretStores: domain.CapabilityUnsupported}}, func(ssReq) (int, string) { return http.StatusOK, "{}" })
	if !errors.Is(err, ports.ErrUnsupportedOnBuild) || len(seen) != 0 {
		t.Errorf("unsupported: err %v, sent %q; want ErrUnsupportedOnBuild and nothing sent", err, paths(seen))
	}
}

// log/slog's JSON handler marshals a struct's fields as they are and resolves LogValuer only on the attribute's own value, so a type
// that holds a Secret must log itself: no way of handing a store or its login to slog may print a token.
func TestSecretStoreValuesDoNotLogTheirSecrets(t *testing.T) {
	const token = "s3cr3t-token-value"
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	auth := domain.TokenAuth(token)
	log.Info("x", "secret", domain.Secret(token), "auth", auth,
		"new", domain.NewSecretStore{Name: "n", URL: "https://v", Auth: auth},
		"patch", domain.SecretStorePatch{Auth: &auth},
		"test", domain.SecretStoreConnectivityTest{URL: "https://v", Auth: auth},
		"spec", usecases.SecretStoreSpec{Name: "n", URL: "https://v", Auth: auth})
	if strings.Contains(buf.String(), token) {
		t.Fatalf("a log line carries the token: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "redacted") {
		t.Fatalf("the log line shows no placeholder, so the test saw nothing: %s", buf.String())
	}
}
