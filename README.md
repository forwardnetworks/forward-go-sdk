<p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/forward-labs.svg">
    <img src="docs/brand/forward-labs-light.svg" alt="Forward Labs" width="260">
  </picture>
</p>

# Forward Networks Go SDK

`forward-go-sdk` is a reusable Go client for the Forward Networks REST API.
It is intended for Terraform providers, Encore services, MCP servers, and
other Go programs that need the same authenticated API contract.

The SDK currently provides:

- explicit user, service, collector, browser-cookie, and unauthenticated
  principal modes; Basic credentials and API tokens (`accessKey:secret`) remain
  supported
- safe appliance URL and request-path handling
- caller-supplied `http.Client` support for tracing, proxies, custom CAs, and
  application-specific timeouts
- typed API errors with HTTP status inspection and stable classifications for
  collection conflicts, unprocessed snapshots, missing networks, and auth
- cheap `ForNetwork` clones that share transport/credentials for multi-tenant
  services, plus a fail-closed unavailable client
- typed Version, Networks, Snapshots, and NQE services
- device, credential, cloud-source, collection-task, and workspace lifecycle
- device-tag assignment and collector-authenticated performance upload
- stateful pollers and callbacks for long-running operations
- typed preview bindings for Predict, AI Chat, AI Assist, webhooks,
  organizations, and organization properties
- snapshot-bound persistent checks with a non-empty scoring guard
- explicit per-track capability profiles and runtime capability evidence
- typed coverage for every Forward method+route in the audited consumer inventory,
  enforced by `coverage_manifest_test.go`
- a safe `Raw` service for other `/api` endpoints not typed yet

The module has no third-party runtime dependencies.

## Layout

The SDK is built in hexagonal layers under one module path:

- the root package `forward` holds `Client`, `Config` and the constructors, and wires the layers together;
- `domain` holds the API's value types and the rules about them, with no I/O;
- `ports` holds one interface per API family (what a `Client` field sends), plus the transport-carrying values such as
  `Response` and `ErrorResponse`;
- `usecases` holds one struct per family, embedding its port, plus the composites that combine calls, `Poller` and the
  resumable operations;
- the HTTP client and the access-table loaders are internal adapters, which you never import.

A consumer usually imports the root, `domain` for the value types, and `ports` for errors. To fake one API family in a test,
implement its port and embed the interface. Coming from v0.8.x, see [docs/migrating-to-v0.9.md](docs/migrating-to-v0.9.md):
`cmd/migrate-v09` rewrites your imports and names.

## Install

```sh
go get github.com/forwardnetworks/forward-go-sdk/v26
```

Versions are calendar versions, `vYY.M.N`: `v26.12.0` goes with Forward's 26.12 release line, and `N` counts the SDK's own releases in that line. Go requires the module path to end in the major, so the path carries the year (`.../v26`) and changes each January; `import "github.com/forwardnetworks/forward-go-sdk/v26"`. Routes are checked against Forward's source at the pinned builds, not against a running Forward.

## Typed API usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	forward "github.com/forwardnetworks/forward-go-sdk/v26"
)

func main() {
	client, err := forward.NewClient(forward.Config{
		BaseURL:  "https://fwd.example.com",
		APIToken: "access-key:secret",
		UserAgent: "my-forward-tool/1.0",
	})
	if err != nil {
		log.Fatal(err)
	}

	networks, _, err := client.Networks.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, network := range networks {
		fmt.Println(network.ID, network.Name)
	}
}
```

## Stateful operations and callbacks

Long-running operations return a `Poller[T]` that retains the most recent
server state. `Wait` is context-cancelable and can publish each transition to
Encore events/SSE, Terraform diagnostics, logs, or metrics.

For collection, use the composite operation. It captures the newest existing
snapshot as a baseline, follows the collector task, identifies only the newer
`COLLECTION` snapshot, and waits for processing. Its handle is JSON-safe and
can be stored by a caller before a worker returns:

```go
operation, _, err := client.CollectorTasks.StartCollectionOperation(
	ctx,
	networkID,
	domain.CollectionStartOptions{},
)
if err != nil {
	return err
}

handle := operation.Handle() // persist this durable value
snapshot, err := operation.Wait(ctx, ports.CollectionWaitOptions{
	PollInterval: 5 * time.Second,
	OnUpdate: func(update ports.CollectionOperationUpdate) {
		log.Printf("collection %s -> %s", update.Previous.Phase, update.Current.Phase)
	},
})

// After a process restart:
operation, err = client.CollectorTasks.ResumeCollectionOperation(handle)
```

Collection waiting has independent snapshot-appearance and snapshot-processing
deadlines. Once a snapshot has appeared, it must be absent from several
successful observations before the SDK reports `ErrSnapshotDisappeared`.

Asynchronous imports use the same model. `StartUploadOperation` forces
`async=true`, returns a durable `SnapshotOperationHandle`, and supports
`Snapshots.ResumeOperation`.

Lower-level task-only operations still use the generic poller:

```go
operation, _, err := client.CollectorTasks.StartOperation(ctx, networkID)
if err != nil {
	return err
}

task, _, err := operation.Wait(ctx, ports.PollOptions[domain.CollectorTask]{
	Interval: 5 * time.Second,
	OnUpdate: func(update ports.PollUpdate[domain.CollectorTask]) {
		log.Printf("collection %s -> %s", update.Previous.Status, update.Value.Status)
	},
})
```

Equivalent generic handles exist for asynchronous NQE, Predict snapshot
processing, and AI chats. `Config.Hooks` observes sanitized request/response
events without exposing authentication, query values, or bodies. Forward
outbound callbacks are managed separately through `client.Webhooks`.

`Event.Operation` and `Event.AuthMode` describe the logical SDK call. An
injected `http.RoundTripper` can read `MetadataFromRequest` on every transport
attempt. This keeps operation-level telemetry in hooks and attempt-level retry
telemetry in the transport without selecting a metrics backend.

## Principal modes and sessions

The zero `AuthMode` preserves per-user behavior. Factories should set
`AuthModeService` for support/admin credentials, `AuthModeBrowser` for cookie
sessions, and `AuthModeNone` only for deliberate reachability/CSRF operations.
Collector registration returns a `CollectorRegistration.Identity()`; pass that
identity to `Performance.UploadWithIdentity` rather than reusing the API user's
credential.

CBR and legacy browser routes are exposed only by typed `Backups` and `Browser`
methods. `Raw` and public `NewRequest` remain restricted to `/api`, so adding
root-route coverage did not broaden arbitrary credential-bearing requests.

## Direct REST binding

Use `client.Raw` for a Forward endpoint outside the checked inventory
while it is not yet exposed as a typed service:

```go
var result json.RawMessage
resp, err := client.Raw.DoJSON(ctx, "POST", "/api/new-release-feature",
	map[string]any{"enabled": true}, &result)
if err != nil {
	if ports.IsStatus(err, 404) {
		// Handle a missing resource.
	}
	return err
}
_ = resp
```

`Raw.Do` also accepts arbitrary headers and an `io.Reader`. The lower-level
`NewRequest` and `Do` remain public. All paths are restricted to `/api` on the
configured appliance so Basic credentials cannot be redirected to another
host.

## Stable and preview APIs

Published Forward OpenAPI descriptions define the stable surface. Endpoints
found only in application controllers or current consumers are marked
`Preview` in Go documentation because their routes, request bodies, feature
flags, and permissions can change between Forward releases.

| Service | Contract | Initial coverage |
| --- | --- | --- |
| `Version` | Published | appliance version |
| `Networks` | Published | list, create, update, delete |
| `Networks.CreateWorkspace` | Published | workspace networks and source selection |
| `Devices` | Published | modeled devices and streaming raw files |
| `ClassicDevices` | Published | collection-source CRUD with raw field preservation |
| `Credentials` | Mixed | typed CLI/HTTP CRUD; dynamic preview SNMP CRUD |
| `CollectorTasks` | Mixed | list, start, get, stop, progress, wait/callback |
| `CloudAccounts` | Preview | AWS-oriented CRUD plus dynamic provider fields |
| `Snapshots` | Mixed | tolerant list/resolve, subset ZIP export, multipart merge/upload, download |
| `Checks` | Preview | list/evaluate, persistent create, name lookup, non-vacuous scoring |
| `DeviceTags` | Preview | definition batch, assignment batch, list/expansion |
| `Performance` | Preview | typed metrics/history/health, synthetic generation, collector-authenticated binary upload |
| `NQE` | Published | sync queries, async executions, results/JSONL, diffs, query library |
| `Predict` | Preview | change sets, CLI and BGP drafts, predict, result history |
| `AI` | Preview | chat lifecycle, prompts, polling and messages |
| `AIAssist` | Preview | NQE, documentation, Predict and diff assists |
| `Properties` | Preview | current-org, supported-org and global properties |
| `Organizations` | Preview | current tenant plus support/admin lifecycle |
| `Admin`, `Users` | Preview | support user/network lifecycle and current-user tokens/password |
| `Collectors`, `Collections` | Preview | registration identity, attachment, settings, legacy collection/progress |
| `Endpoints`, `Locations`, `Proxies`, `Topology` | Preview | source/site/proxy/topology contracts |
| `Backups`, `Browser` | Preview | root-scoped CBR and cookie/CSRF/session workflows |
| `Integrations`, `Configuration`, `Banners` | Preview | Infoblox/Rapid7/ServiceNow, deployment config, custom banners |
| `AccessControl`, `SAML`, `Users.Roles` | Preview | device access labels, access control groups (nil networkRoles = org admin), SAML settings, user roles |
| `Webhooks` | Preview | outbound callback CRUD and connectivity tests |
| `WanCircuits` | Published | WAN circuit CRUD, a guarded replace-all, and backdate |
| `Vulnerabilities` | Published | CVE list with per-OS result counts, per-device verdicts for one CVE, paged CVE-OS view |
| `SoftwareCentral` | Preview | fwd.app deployment-artifact catalog, presigned download URL, credential-free file download, appliance OVA listing |
| `Raw` | Any | forward-compatible access to every `/api` route |

Snapshot compatibility flags include `async`, `excludeFailedDevices`,
`skipSnapshotProcessing`, and `skipUnprocessed`. `ExtraQuery` is available on
snapshot list/upload options so a caller can use a version-specific flag before
the SDK grows a typed field. Typed fields take precedence over duplicate
`ExtraQuery` values.

```go
async := true
snapshots, _, err := client.Snapshots.List(ctx, networkID, ports.SnapshotListOptions{
	SkipUnprocessed: &async, // Preview
})

execution, _, err := client.NQE.Start(ctx, networkID, snapshotID,
	domain.NQEExecutionRequest{QueryID: "FQ_example"})

chat, _, err := client.AI.StartChat(ctx, networkID, snapshotID,
	"Which devices have critical configuration risks?") // Preview
```

AI APIs require the corresponding organization properties and a deployment
with AI capability. Predict and its assists likewise require their Predict
properties and normal network permissions. Property names are deliberately
dynamic because Forward versions expose different sets; pass the name returned
by that appliance as an `OrgProperty` value.

Primary and stable appliances can run different appserver builds. Bind a tested
profile rather than inferring feature support from a release string:

```go
client, err := forward.NewClient(forward.Config{
	BaseURL:   applianceURL,
	APIToken:  token,
	NetworkID: tenantNetworkID,
	Capabilities: domain.CapabilityProfile{
		Track: "stable",
		Build: expectedBuild,
		Features: map[domain.Capability]domain.CapabilitySupport{
			domain.CapabilityPredict: domain.CapabilitySupported,
			domain.CapabilityStructuredBGPAdvertisements: domain.CapabilityUnsupported,
		},
	},
})
```

Unlisted capabilities remain `unknown` and are attempted normally. Explicitly
unsupported capabilities fail before a request. Successful calls become runtime
evidence shared by every `ForNetwork` clone. `Version.Get` records build/release
for diagnostics; it does not guess feature support.

Checks attach to snapshots, not directly to networks. Use
`Checks.CreatePersistent` on a real snapshot to carry a corpus onto later
snapshots of that same network. Scoring code should use `Checks.ForScoring`; an
empty corpus returns `ErrNoChecks` instead of allowing a vacuous 0/0 pass. Pass
`CheckRequirements` with the gate's required names/patterns to reject a partial
corpus as `ErrCheckCorpusIncomplete` too.

Predict callers must use `Predict.StageBGPAdvertisement` for new BGP
originations. On affected builds, CLI `network <prefix>` becomes a CONFIG seed
that Predict silently discards. Forward Predict does model withdrawal:
`Predict.WithdrawBGPAdvertisement(s)` withdraws a received advertisement by key
and `Predict.RestoreBGPAdvertisement(s)` drops what is staged for a key. A CLI
`shutdown` of a neighbor outside the snapshot removes the session but not the
routes learned from it, so model a peer loss with a withdrawal.

## Testing code that uses the client

`forwardtest` is a fake Forward appserver for your own tests (`import "github.com/forwardnetworks/forward-go-sdk/v26/forwardtest"`). It answers
an unmapped route with Forward's own "No endpoint" 404, and its canned errors (`RateLimited`, `FeatureGated`, `MissingPermission`,
`Unauthorized`, `ActionNotSupported`, `SnapshotNotProcessed`) carry the bodies the appserver writes, so they classify as the same
`domain.ErrorKind` as the real thing. It also scripts Predict BGP staging and diffs, NQE paging, check diffs that are still
PROCESSING, and received BGP advertisements. Replies are served in order (the last repeats), which scripts a flaky call and its recovery
against `RetryPolicy`.

```go
srv := forwardtest.New(t)
srv.Handle(http.MethodGet, "/api/networks", forwardtest.RateLimited(1), forwardtest.JSON(http.StatusOK, networks))
client := srv.Client(func(c *forward.Config) { c.Retry = forward.DefaultRetryPolicy() })
```

## Design direction

The published OpenAPI descriptions under the Forward application source tree
are the schema and endpoint source of truth. The initial SDK keeps its transport
hand-written and small while typed services are added from those descriptions.
This lets consumers migrate incrementally without blocking on complete API
generation or forcing a generated transport abstraction on Terraform and
Encore.

What the calls do that their names do not say (a `PutBatch` replaces the whole
device, a disabled-commands patch replaces the whole map, an empty C2S filter
fails collection, offset/limit NQE pages have no stable order, GC time is a
cumulative counter, which permission a typed 403 names) is in the `fwdctl` help
topics, which need no credentials: `go run ./cmd/fwdctl help writes`, `reads`,
`permissions`, `tls`. The method doc comments carry the evidence for each.

Retries are opt-in. The zero `Config.Retry` retries nothing. With a
`RetryPolicy{MaxAttempts, Delay, MaxDelay}`, the client repeats a request only
when doing so cannot duplicate a mutation:

- 429 and 503 usually mean the request was turned away before it was processed,
  so any method is repeated (usually, not provably: `WithoutRetry` is the
  per-call opt-out);
- a failure to OBTAIN a connection (a dial error, a TLS handshake timeout)
  means not a byte of the request was written, so any method is repeated. The
  client knows this from net/http's own connection trace; a certificate failure
  is not repeated (it is permanent), and an injected `RoundTripper` that does
  not fire the trace counts as unknown, below;
- any other transport error, a 502, a 504 or another 5xx leaves the outcome
  unknown, so only GET, HEAD, OPTIONS, PUT and DELETE are repeated. A proxy that
  gave up waiting says nothing about whether the appserver finished a POST;
- 501 (the route is absent from this build) is never retried.

`WithIdempotent(ctx)` marks the calls made with that context as safe to repeat
(the caller asserts that applying them twice is applying them once, as for a
PATCH that sets a value), so a transport error after the request was written or
a 5xx is retried for them too; it enables nothing by itself, `RefusedOnly`
still overrides it, 501 is still never retried, and it covers every request made
with that context, so keep it off composite calls that also create something.

`WithoutRetry(ctx)` is the opposite: requests made with it are sent once and the
first answer, a 429 or 503 included, is returned, for a write whose duplicate is
worse than its failure on a client whose policy is set for reads. A 503 is not
proof a request went unprocessed (Spring maps an asynchronous handler's timeout
to 503, which can come after the work started). It wins over `WithIdempotent`.

A `RoundTripper` under `Config.HTTPClient` that refuses a request for good (a
client-side guard, a policy check) can return an error that wraps
`domain.ErrPermanent`, or has a `Permanent() bool` method answering true. The
retry loop then returns it at once for every method instead of backing off;
`errors.Is` still reaches your own error.

`DefaultRetryPolicy()` is a sensible starting point: five attempts, exponential
backoff from one second capped at two minutes, half jitter. Forward's API rate
limiter locks the whole user out (more than 2000 requests a minute by default,
for one minute by default and at most 60): the 429 says how long in
`Retry-After`, `errors.Is(err, ErrRateLimited)` and `RateLimitLockout(err)` read
it, and with a retry policy every request on the client (and its `ForNetwork`
clones) shares one cooldown instead of each discovering the lockout itself. A
lockout longer than `MaxDelay` is returned, not slept through. A different lock
is the account lock after repeated failed logins: a 401, `ErrAccountLocked`
(it still matches `ErrAuthentication`), no `Retry-After`, never retried; stop
sending the credential rather than retrying it.

Backoff doubles from `Delay` (default 500ms) and is capped at `MaxDelay`
(default 5 minutes). A `Retry-After` header is honored; when it asks for longer than
`MaxDelay`, the 429 or 503 is returned to the caller instead of sleeping. A
request body that cannot be rewound is never resent. Applications with other
requirements can still supply an `http.Client` with their own transport.

`RefusedOnly: true` narrows this to 429 and 503 alone, for callers that want a
bounded read rather than one that rides out an unhealthy appserver. `Jitter`
(a fraction in [0, 1]) randomizes each backoff wait downward so clients refused
together do not retry together; `Retry-After` is always honored exactly.

## Development

```sh
go generate ./...
go test ./...
go vet ./...
go run ./cmd/skyforge-coverage \
  -audit /path/to/skyforge/docs/forward-api-sdk-migration-audit.md
```

The complete Forward controller surface is larger than the audited inventory.
See `COVERAGE.md` for the machine-generated coverage matrix and
`docs/api-coverage.md` for broader SDK direction. The manifest's consumer-tree
fingerprint deliberately makes any consumer Go change require a
reviewed refresh rather than allowing coverage drift to stay silent.

## May this account do X?

Forward has no route that lists what an account may do, but it enforces role-based access from a table in its own source. `AccessTable`
reads that table AT RUN TIME from a local Forward checkout (`FORWARD_SOURCE`) or a private JSON copy (`FORWARD_RBAC_TABLE`, made with
`go run ./cmd/rbacdump`), and `Users.Access` / `Access.Can` answer yes, no or unknown for the calling credential's session roles. The
table is Forward's per-operation permission matrix, so this module commits only the parser and the evaluator, never the table; keep the
JSON copy out of public repositories. With no table every answer is unknown. A yes does not promise success (a licence facet, an org
property or the object's state can still refuse), which is why the answer reports the facet. `NetworkRoleAtLeast` needs no table.

## License

This module is source-available under the [Fair Core License, Version 1.0, ALv2 Future License](LICENSE) (FCL-1.0-ALv2); it is
not open source. You may use, copy, modify and redistribute it for any purpose other than a Competing Use, and each release becomes
available under the Apache License, Version 2.0 on the second anniversary of its release. Releases up to and including v0.8.59 were
published without a license file. [NOTICE](NOTICE) has the details, including the licenses of the `fwdctl` command's dependencies.
