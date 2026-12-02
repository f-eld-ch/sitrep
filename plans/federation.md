# Federation of SitRep servers over gRPC

Status: **designed, not started**. The export/import work it builds on ([incident-export-import.md](incident-export-import.md)) is
implemented (branch `feat/incident-export-import`); see "What the implementation showed" below. It provides the event-copy plumbing (canonical hash, `ReadIncident`,
`AppendReplicated`, `MessageCounter.Seed`, the `sitrep.transfer.v1` messages, the hidden-incident import,
`incident.export`, `IncidentTransfer`). PR #2020 (telemetry ingest design) shares the transport, the
`Authenticator` interface and the key infrastructure; it is referenced by number because its document is not
merged.

## What the implementation showed (updated after export/import was built)

Facts from the finished export/import work that change or confirm the assumptions below.

**Confirmed**

- JCS canonical hashing works across PostgreSQL and SQLite: a randomized `jsonb` round trip hashes alike on
  all backends (conformance suite), and the PG to SQLite and SQLite to PG round trips pass under
  `-tags integration`. `jsontext.Value.Canonicalize` from the standard library was enough.
- No protobuf message per event was needed. The Go event structs stay the source of truth, and the schema
  snapshot and golden events (`eventcatalog` tests) guard the stored contract. Adding events to
  `IncidentTransfer` (`Published`, `Paused`, ...) means running `go test ./internal/core/domain/eventcatalog
  -update` and reviewing the diff.
- A hidden, owner-less restricted `IncidentAccess` stream keeps an incident out of every list. The import
  uses it, and the federation inbox can use it unchanged.
- Batched `AppendReplicated`, one transaction per batch, and resuming by comparing canonical hashes of what is
  already stored (skip identical, refuse divergent) works and is the pattern ingest on B should reuse. It lives
  in `internal/core/service/import_run.go` (`loadExisting`, the loop in `Events`) and should be moved into a
  shared helper when ingest is written.

**Different from the plan**

- `ReadIncident` returns every stream of the incident, including `IncidentAccess` and `IncidentTransfer`. The
  caller must filter with `eventcatalog.Transferable`. The publisher has to do the same, and the central
  mirror guard must treat `IncidentTransfer` as B-local like `IncidentAccess` and `FederatedIncident`.
- The access read model lags a moment behind a write. Anything done right after creating access (linking a
  parent, checking the importer's rights) cannot rely on the checker. Import got `LinkImportedIncident`, an
  unchecked variant, for that. The accept flow of the inbox has the same problem and can use the same approach.
- The server now knows its public address: the option `public-url` (Helm `publicUrl`) names it in bundles by its
  domain. Federation reuses it as the base URL in invites and token claims (`iss`, `aud`), so no new setting is
  needed for that. A stable instance identity (keys) is still to come with `FederationIdentity` (step 2).
- Detecting an incident that exists only as an archived read-model row is not solved: export answers "not
  found" for it and verbatim import cannot see it. Ingest rule 3 (refuse archived incidents) needs the same
  check, so build one small port (`archived_incidents` lookup) and use it for import, export and ingest.
- Bundle reading is callback based (`BundleHandler`): events arrive in verified batches, hash chain checked
  per stream, blobs as readers that fail on a checksum mismatch. `PushEvents` ingest can implement the same
  handler interface for a batch, so validation code is shared.
- The import job needs a staging directory and polling because a file can be large. Federation uses unary
  batches and needs neither; the staging design does not carry over, and the multi-replica note (shared
  volume or sticky requests) does not apply to it.
- Imported events carry `metadata.origin = {kind: "import", ...}`. Federation uses `kind: "federation"` in
  the same key.
- `IncidentService.LinkImportedIncident` and `InitializeHidden` exist; the mirror's parent link will be an
  event on the `FederatedIncident` stream instead, as planned.

**Not done in export/import, relevant here**

- The server now creates its Ed25519 signing key on first start (`InstanceIdentity` events for the public history,
  table `instance_key` for the private half, optional AES-GCM encryption) and publishes `/.well-known/jwks.json`.
  This is federation step 2 done early; what is left of it is rotation (`RotateKey`, signed by the previous key) and
  the admin page. `KeyRetired` and `RetireKey` exist already.
- No signing: bundles are unsigned, the preview says so. Step 7 below.
- Actor directory in bundles, so names of authors from another server are not shown.
- No OpenTelemetry metrics for exports and imports, only spans and logs. Federation should add counters for
  batches, events and errors per peer.
- Whole-day time shift uses the server's local time zone; there is no `import.time-zone` option.

**Revised sizes** (small, medium, large): transport S, keys M, peering L, receiving L (shared validation and
resume code exists), publishing M, blob calls S (blob validation and framing exist), signed bundles S.

## Refinements from the export/import plan (these override the text below)

- **Reserved metadata key `origin`** replaces the key `federation` used below. Provenance of replicated
  events is `{kind: "federation", peer, receivedAt}`, excluded from the canonical hash, like imports use
  `{kind: "import", ...}`.
- **Aggregate `IncidentTransfer`** replaces `Publication`: one stream per incident, ID
  `uuid.NewSHA1(incidentID, "transfer")`, events `Exported`, `ImportedFrom` (from the export/import work),
  plus `Published`, `Paused`, `Resumed`, `Withdrawn` added by federation.
- **Action `incident.export`** replaces `incident.federate`. It is granted to owner and manager and
  special-cased like delete in open-operational mode (done in the export/import work). Publishing reuses it.
- **Bundle and API share messages:** `sitrep.transfer.v1` (`Event`, `EventBatch`, `BlobChunk`, ...).
  `PushEvents` and `PutBlob` carry these messages. Buf tooling and generated code exist from the first plan.
- **Store ports exist already:** `ReadIncident`, `AppendReplicated` (verbatim rows, explicit `recorded_at`,
  index upsert, `ErrConflict` on unique violation), `MessageCounter.Seed`. Idempotency and hash comparison
  live in the service, not in the adapters.
- **`eventcatalog`** lists all aggregates and event types; ingest uses it to decode and `Apply` events.
- **Derived IDs** do not break lookups (the message-map division and layer are found by `Kind`), so a plain
  remap is safe in imports; this does not affect replication, which keeps IDs.
- **Hidden import is the template for the inbox:** a restricted `IncidentAccess` stream without grants
  (`InitializeHidden`) keeps an incident out of every list until it is accepted.
- **Pieces already done by the first plan** (skip in the order below): the canonical hash, the schema
  snapshot and golden events, `ReadIncident`/`AppendReplicated`, the bundle format and `FuzzBundleReader`,
  `Rekey`, the export and import UI, blob validation like uploads.
- **Revised order of work:** (1) transport (Connect service on top of the existing messages, dispatch
  before Echo, optional h2c, auth interceptor), (2) keys and `FederationIdentity`, (3) peering (aggregate,
  projection, admin page, connection code), (4) receiving on B, (5) publishing on A, (6) blob calls over the
  API and actor names, (7) sign bundles with the instance key.

## Open questions

- Whether the unauthenticated `Enroll` endpoint needs rate limiting beyond the invite check.
- Config for the allowed private address ranges for `joinFederation` (SSRF rule in section 8).
- Actor name directory: where names live on B (`federation_actor` versus a users-table extension).
- Whether mirrors may be exported (current rule: system admins only).

## Implementation status

| # | Step | Status |
|---|------|--------|
| 1 | Transport on the existing transfer messages | [ ] |
| 2 | Keys and `FederationIdentity` | [ ] |
| 3 | Peering: `FederationPeer`, projection, admin page, connection code | [ ] |
| 4 | Receiving on B: ingest, `FederatedIncident`, guard, jobs skip mirrors, inbox | [ ] |
| 5 | Publishing on A: `IncidentTransfer` events, publisher worker, UI | [ ] |
| 6 | Blob calls and actor names | [ ] |
| 7 | Signed bundles | [ ] |


## Context

Regional servers (A, e.g. "Region Emmental") should be able to connect an incident as a **child incident**
of an incident on an upstream server (B, e.g. "Kanton"). PR #2020 (design doc only, no code) specifies a
gRPC API for telemetry ingest (Connect-go, Buf, same port). Its review proposes database-backed JWTs and
names federation as a future scope. This plan reuses that stack for federation:

- A streams the domain events of a published incident to B.
- B stores them verbatim in its own event store, and its existing projections build the read models.
- Servers are connected once by administrators in the admin UI, with an invite link that carries a JWT.
  Keys are created and rotated automatically.
- Mirrored incidents are read-only on B and clearly marked as federated from A.
- The same wire format is used for exporting and importing incidents in the UI.
- Publishing an incident upstream is a deliberate per-incident action on A.

Decisions made:

| Question | Decision |
|---|---|
| Who sets the parent on B | B links it. Published incidents land in an inbox on B, and a Kanton manager accepts one and links it under a Kanton incident. |
| What withdrawal does | Freezes the copy on B: read-only and "no longer updated". B may remove it locally. |
| Wire shape | Unary Connect/gRPC calls (`GetSyncState`, `PushEvents`, `PutBlob`, `Withdraw`) in batches that A pushes when there are new events. Chosen after review over a bidirectional stream: it works over HTTP/1.1, so no ingress changes are needed. |
| Deferred past v1 | Sealed (HPKE) bundles only. Plain signed export, automatic key rotation, the hash chain and the connection code stay in. |
| Source deletes an incident | The copy stays visible and read-only with a "deleted at source" banner. An admin on B can discard it. |
| Listeners | A single port. gRPC and HTTP/GraphQL are split by protocol, path and content type. |
| UI auth | Stays on HttpOnly cookies. A unified principal layer serves cookie sessions, peer JWTs and later telemetry clients. |

Facts from the codebase that shape the design:

- **Event identity:** events are keyed by `(stream_type, stream_id, version)`. The global order is a local,
  opaque `Cursor` (`(xid,seq)` on PG, `seq` on SQLite), so it does not carry across servers. Stream IDs are
  UUIDv7, or derived from the incident ID (`feature.DeriveID`, `MessageMapDivisionID`), so they are globally
  unique and stay valid when copied verbatim.
- **Message numbers** are assigned on A and travel inside `message.Recorded`. B never assigns numbers for
  mirrored incidents.
- **`IncidentAccess` uses the incident's UUID** under a different stream type. B can therefore keep its *own*
  local access stream for a mirrored incident, as long as A's access stream is never replicated.
- **The hierarchy is a two-level, no-cycle tree.** `ParentLinked` is stored on the *child's* Incident stream.
  `HasChildren` queries the events table (`eventstore/{postgres,sqlite}/hierarchy.go`). Child layers,
  features and resources bubble up through `visibleIncidentIDs` (`queries/*/queries.go`), so a linked child
  appears in the Kanton view automatically.
- **Projection handlers depend only on events.** The Access handler reads `Metadata["actor"]`, and handlers
  use `OccurredAt`/`RecordedAt`.
- **`EventStore.Append` takes an aggregate.** No port writes foreign events as-is, so a new port is needed.
- **Auth:** the server has OIDC cookies only. There is no bearer handling, no signing keys and no JWT
  library (go-jose v4 is indirect). The server is Echo v5 behind one `http.Server`
  (`server/server.go:60`), and Go 1.27 gives `http.Server.Protocols` (unencrypted HTTP/2).

---

## 1. Transport: one port, protocol switch

- Add Connect-go (`connectrpc.com/connect`). Generate code with Buf through `go generate`, as #2020 does.
  Protos live in `api/proto/sitrep/federation/v1/federation.proto`.
- Connect handlers are plain `net/http` handlers. Dispatch to them *before* Echo, in the
  `http.Server.Handler` (`server/server.go:60`): all generated service handlers (`path, h :=
  NewFederationServiceHandler(...)`, later the telemetry one) are registered on one `http.ServeMux` in
  `server/grpc.go`. A request goes to that mux if `mux.Handler(r)` finds a registered pattern, and to the
  Echo router otherwise. So a new service routes itself by being registered, nothing hard-codes a prefix,
  and no UI route can collide (a check for `/sitrep.` would be fragile: the UI serves root files such as
  `logo.svg` and `robots.txt` today, and could add `sitrep.*` ones). Going through `echo.WrapHandler` would work technically
  (Echo's `Response` supports `Flush` and `Unwrap`), but every call would also pass `echootel` (one span
  for a whole stream), the cache-control and static middlewares, and it would be easy to mount it under
  the cookie-based `RequireLogin` by mistake.
  - Connect and gRPC requests always use the path `/<pkg>.<Service>/<Method>`, with a Connect or
    `application/grpc*` content type.
  - The path decides the routing, and a small guard returns `415` for another content type on those paths.
  - The UI, GraphQL and health routes are unaffected.
  - **Standard paths, no shared prefix.** Native gRPC clients (grpc-go, grpcurl, most telemetry daemons)
    cannot use a path prefix: the method path is fixed by the protocol, and gRPC targets have no base path.
    So the services stay at their standard paths.
- **Unary calls work over plain HTTP/1.1.** The Connect protocol runs over HTTP/1.1 and HTTP/2, so the
  federation API needs no change to the ingress, the Helm chart or the per-cluster annotations (the chart
  has none for this today, and the ingress class and annotations in `../sitrep-gitops` depend on the
  cluster). The Connect client on A uses the Connect protocol by default.
- **Optional, for native gRPC clients** (telemetry daemons, `grpcurl`): in `server/server.go`, set
  `s.Server.Protocols = new(http.Protocols)` with `SetHTTP1(true)`, `SetHTTP2(true)` and
  `SetUnencryptedHTTP2(true)`. gRPC needs HTTP/2, so behind a TLS-terminating proxy it works only if the
  proxy forwards h2c. Native TLS (`server/tls.go`, including autocert) negotiates h2 through ALPN already.
  The docs state that federation itself doesn't depend on this.
- **An optional separate port** (`grpc.port`, default 0, meaning shared), as #2020 also foresees.
  - The Connect handler is a plain `http.Handler`, so a second `http.Server` with the same TLS configuration
    costs about 20 lines.
  - Use it when network policy, firewall allowlisting of peer IPs, a dedicated LoadBalancer, or mTLS (later)
    should apply only to the server-to-server traffic.
  - The invite carries an explicit `grpc_url` claim (defaulting to the base URL), so peers work with
    either setup.
- **Short calls, so no streaming concerns.** Every call is a unary request with a deadline and a capped
  batch size, so graceful shutdown (`Shutdown`, 5 s) drains them normally and a retry lands on another pod.
  The server has no read or write timeouts today, so the handlers set per-call context deadlines.
- Install the OTel interceptor `otelconnect` so traces stay consistent with `otelecho` and `otelgqlgen`.
- New file `server/grpc.go` with option `WithConnectHandler(path string, h http.Handler)`. It is registered
  from `internal/cli/serve.go`.

## 2. Identity, keys and the onboarding workflow

**Instance identity.** Each server has an Ed25519 key pair, because a server can be both downstream and
upstream (Region → Kanton → Bund).

- **Fully automatic, no admin step.** On `serve` startup, the server creates the key in the new
  `federation_key` table if no active key exists. The insert is idempotent with a unique constraint, so
  several replicas starting at once are safe.
  - The plain table holds only the `kid`, the encrypted private key and `retired_at`. The public side of
    the key's life (created, rotated, retired) is event-sourced, see "Where state lives" below.
  - The private key is encrypted with AES-GCM when the optional config `federation.key-encryption-key` is
    set (a Helm secret). Otherwise it is stored unencrypted (the database holds no other secrets today),
    the startup log and the admin page warn about it, and the docs recommend setting the key. Whoever can
    read the table can impersonate this server to its peers.
- **Automatic rotation**, default every 180 days.
  - The server creates a new key and announces it to every upstream with `RotateKey`, signed by the old key.
  - It keeps the old key active for verification during an overlap window.
  - The UI shows the key fingerprint and the date of the next rotation. There is a "rotate now" button for
    suspected compromise.
- This is the same `signing_key` infrastructure proposed in the #2020 review, so telemetry tokens can share
  it. Implement it as `internal/platform/keys`.

**Invite flow** (done once per pair of servers, entirely in the admin UI; there is no CLI):

1. **B admin creates an invite** in System administration → "Connected servers" → "Invite server".
   - They give a name ("Region Emmental"), the invite's validity (default 24h) and an optional expiry for
     the connection itself.
   - The UI shows a copyable link: `https://kanton.example.ch/federation/join#<invite-jwt>`.
   - The invite JWT is signed by B's key. Claims: `iss` = B's base URL, `aud` = `sitrep-federation-invite`,
     `jti`, `exp`, `peer_name`, `connection_expires_at`, and `cnf.kid` = B's key thumbprint.
   - B records the invite as an `InviteIssued` event, and enrollment consumes it exactly once (see "Where
     state lives" below).
2. **A admin joins** in the same page on A → "Connect to upstream server" by pasting the link.
   - A previews the invite: B's name, URL and key fingerprint, plus the expiry.
   - The admin confirms. Opening the link in a browser that is logged in on A goes straight to this
     preview.
   - A calls B with `Enroll(invite_jwt, a_public_jwk, a_name, a_base_url)`.
   - B checks that the invite is valid and not yet used, then creates a `Peer`.
   - B returns `peer_id`, its public JWK and its name. A checks B's JWK against the invite's signature and
     `cnf.kid`, which gives mutual pinning on top of TLS.
   - A stores an `Upstream` record (url, peer_id, B's key).
3. **Every later call** carries `Authorization: Bearer <assertion>`, a JWT signed by A's key (private-key JWT,
   as in RFC 7523). Claims: `iss` = `sub` = peer_id, `aud` = B's instance URL, `iat`, `exp` ≤ 5 min, `jti`.
   - B verifies it against the stored public key of that peer.
   - No long-lived bearer secret exists anywhere.
   - B can revoke or expire the connection in its UI.
   - Keys rotate automatically through the `RotateKey` RPC, signed with the current key.

The JWT library is `github.com/go-jose/go-jose/v4`, which is already in the module graph through zitadel.
Pin the algorithms to EdDSA and reject `none`.

**Unified principal.** Add `identity.Principal{Kind (user|peer|client), ID, Scopes}` next to
`identity.Actor`.

- The cookie enforcer keeps setting `Actor` and also sets `Principal{Kind:user}`.
- The Connect auth interceptor (`internal/adapter/inbound/grpc/auth.go`) sets `Principal{Kind:peer}`. It sits
  behind an `Authenticator` interface, as #2020 proposes, so telemetry client tokens plug in later.
- The UI keeps its cookies. No change to the browser flow.
- Peer principals never reach casbin-style policies. The federation service authorizes them by peer
  ownership of the publication (see §4).

**Where state lives: event-sourced (CQRS) or plain SQL table?** Everything that is a decision somebody
made, and that an auditor may ask about later, is event-sourced, like the RBAC grants already are. Only
secrets and rebuildable operational data are plain tables.

- **Event-sourced aggregates** (all with public data only, no secrets):
  - **`FederationPeer`**, one stream per peer, in either direction (this server is the upstream, or the
    downstream). Events: `InviteIssued{name, inviteExpiresAt, connectionExpiresAt, by}`, `InviteRevoked{by}`,
    `Enrolled{publicJWK, baseURL, name}` (consumes the invite), `Connected{...}` (the same for the
    upstream side, after a successful join), `Verified{by}`, `Disabled{by}`, `Enabled{by}`,
    `ExpiryChanged{to, by}`, `KeyRotated{newJWK, signatureByPreviousKey}`, `Removed{by}`. The stream ID is
    the peer ID, which is also the `jti` of the invite. Expiry isn't an event: the aggregate compares the
    expiry with the `now` the service passes in, as the aggregates never read the clock.
  - **`FederationIdentity`**, one stream with a fixed ID like `GlobalAccess`, for this server's *own* public
    key history: `KeyCreated{kid, publicJWK}`, `KeyRotated{kid}`, `KeyRetired{kid}`.
  - **`Publication`** (on A) and **`FederatedIncident`** (on B), per incident, as described above.
  - Together they give the audit trail: who invited, enrolled, verified, disabled, extended or removed a
    server, and when keys rotated. The peer page in the UI shows the stream's history.
- **Exactly-once invites without a table.** `Enrolled` is appended with an expected version. A second
  enrollment with the same link hits the unique `(stream_type, stream_id, version)` key and fails with
  `ErrConflict`, as any concurrent command does. The link is not stored: it is signed again from the
  `InviteIssued` data when the admin asks to copy it.
- **Authentication reads the aggregate, not the read model.** The projection is asynchronous and is
  truncated when a handler's `Version()` changes. If authentication relied on it, a revoked peer would stay
  accepted until the projector caught up, and a rebuild would make every peer unknown. So the interceptor
  loads the small `FederationPeer` stream directly (a handful of events, the same read that every command
  does) and checks `Active(now)` on every call, so disabling or removing a peer takes effect on its very
  next call. The read model is only for the UI lists.
- **Projection and queries.** A `FederationHandler` (name `readmodel.federation`, with `Version()`) fills
  `readmodel.federation_peer`, `readmodel.federation_invite` and `readmodel.federation_identity` for
  Postgres, SQLite and inmem, registered in all three stacks. It is idempotent like the other handlers. A
  `FederationQueries` port serves the admin page. Mutation resolvers return the state DTO from the
  aggregate (`inbound.FederationPeerState`) and never call the queries, so the UI updates its cache from the
  result, as it does for access grants.
- **Plain SQL tables (not event-sourced):**
  1. **`federation_key`** holds `kid`, the AES-GCM encrypted private key and `retired_at`. The event log is
     immutable, kept for years, archived by retention and copied by replication and export, and a private
     key must be destroyable after rotation, so it never goes into an event, not even encrypted. At
     startup the key is written first and `KeyCreated` appended second. If the append loses the race
     against another replica (`ErrConflict`), the loser deletes its own row. A sweep at startup removes rows
     that have no matching event after 10 minutes.
  2. **`federation_outbound`** (publisher checkpoints) and **`federation_actor`** (name directory) are
     rebuildable operational data, like `projection_checkpoint`.
- **No uniqueness invariants across peers.** Two peers with the same name or URL are allowed, so no
  cross-stream guard is needed. The admin page warns about duplicates.
- **Implementation:** the aggregates live in `internal/core/domain/federation/`, and the key repository
  port goes next to `UserRepository` with Postgres, SQLite and inmem implementations, so the end-to-end
  tests run on inmem stacks. Migrations for both databases are kept in sync (AGENTS.md). Neither the key
  table nor the checkpoints are part of an export or of replication. `FederationPeer` and
  `FederationIdentity` aren't owned by an incident, so they aren't replicated, exported or archived by
  retention.

## 3. Server A: deliberate publishing (outbound)

**New aggregate `Publication`** (`internal/core/domain/federation/publication.go`):

- **One stream per incident**, `Owned` by the incident, with the ID `uuid.NewSHA1(incidentID,
  "publication")`. Its state is a map from upstream to status, so publishing to two upstreams needs no
  second stream. It also records exports, which have no upstream.
- Events: `Published{UpstreamID, UpstreamName, by}`, `Paused{UpstreamID, by}`, `Resumed{UpstreamID, by}`,
  `Withdrawn{UpstreamID, by}`, `Exported{by, withAttachments}`. The events give A an audit trail of who sent
  what out of this server and when.
- **A mirror can't be published onward** (`ErrFederatedReadOnly`). That prevents loops and keeps the
  provenance of every incident unambiguous.
- A new incident action, `incident.federate`, is granted to owner and manager in the hard-coded role→action
  `VALUES` of the Access handler. Bump the Access handler's `Version()`.

**GraphQL:**

- Mutations `publishIncident(incidentId, upstreamId)`, `pause…`, `resume…` and `withdraw…`.
- `Incident.publications` returns the status, last acked time and last error.
- The UI adds a "Publish to Kanton" action in the incident settings, with a confirmation that names the
  upstream server.

**Publisher worker** (`internal/adapter/outbound/federation/publisher.go`):

- It runs leader-only, like the projector. Reuse the `ProjectorLock` pattern with its own lock name.
- It wakes on `EventNotifier.Wait`, plus backoff after errors.
- For each active publication it runs this loop: `GetSyncState` (B's per-stream watermarks, the supported
  event types and the missing blobs), then `PushEvents` batches in A's global order until B is current,
  then `PutBlob` for the missing attachments, then it waits for the next notifier wake-up or a 30 s timer.
  A failed call is retried with backoff.
- The checkpoint is stored in a new table `federation_outbound(publication_id, cursor, acked_at,
  last_error)`.
- It reads with a new port method `EventStore.ReadIncident(ctx, incidentID, after Cursor, limit)`, which
  joins `aggregate_index`. Implement it for Postgres, SQLite and inmem, and add it to the conformance suite.
- **The first sync sends the full history from cursor nil.** B's projections need it to build state.
- **Only an allowlist of stream types is replicated:** `Incident`, `Message`, `Layer`, `Feature`,
  `Schadenplatz`, `Resource`, and Telemetry once it exists. `IncidentAccess` and `Publication` are never
  sent.
- **Withdrawal** calls `Withdraw(incident_id)` once (B freezes the mirror), then stops the loop.
  **Pausing** only stops the loop.

## 4. Server B: receiving (inbound)

**Proto sketch:**

```proto
service FederationService {
  rpc Enroll(EnrollRequest) returns (EnrollResponse);
  rpc RotateKey(RotateKeyRequest) returns (RotateKeyResponse);
  rpc GetSyncState(GetSyncStateRequest) returns (GetSyncStateResponse);
  rpc PushEvents(PushEventsRequest) returns (PushEventsResponse);
  rpc PutBlob(PutBlobRequest) returns (PutBlobResponse);
  rpc Withdraw(WithdrawRequest) returns (WithdrawResponse);
}
// All calls are unary. Errors use Connect codes (INVALID_ARGUMENT, PERMISSION_DENIED, FAILED_PRECONDITION
// for "upstream needs upgrade", UNAVAILABLE and DEADLINE_EXCEEDED for retries) with a reason in the details.
// GetSyncStateRequest{incident_id, protocol_version, sitrep_version}
// GetSyncStateResponse{stream_watermarks map, supported_event_types, missing_blob_keys}
// PushEventsRequest{incident_id, repeated Event, directory}   PushEventsResponse{head hashes per stream}
// PutBlobRequest{storage_key, sha256, size, offset, bytes, last}   // 256 KiB chunks, resumable by offset
// Event{stream_type, stream_id, version, event_type, bytes data_json, bytes metadata_json,
//       occurred_at, recorded_at, sha256, prev_sha256}   // JCS-canonical hashes, chain per stream, see §7
```

- Event payloads travel as JSON, with no protobuf type for each event. They are **semantically** identical
  to what A stored, not byte-identical, because PostgreSQL `jsonb` rewrites the text (see "Mixed backends"
  below). Every `sha256` is computed over a canonical form, never over stored bytes.
- **Resuming:** `GetSyncState` returns B's per-stream highest versions for that incident. A skips what B
  already has, so resume does not depend on A's cursor alone, and B keeps no connection state at all, which
  makes any pod behind a load balancer a valid target. If two loops push the same batch (a retry racing a
  slow call), the idempotent append makes the second one a no-op.
- **Version skew:** `GetSyncStateResponse.supported_event_types` lists the (stream_type, event_type) pairs
  B's registry knows. If A would send an unknown pair (A is newer), A pauses the publication with the error "upstream
  needs upgrade" instead of producing dead letters on B. A newer B decodes older events because fields are
  optional.

**Ingest service** (`internal/core/service/federation.go`, using the inbound port `FederationIngest`). For
each batch, inside one transaction:

1. **Check the peer and the incident.** The peer must be active. The incident must be unknown on B or
   already mirrored from *this* peer. A local incident or one from another peer is refused with
   `PERMISSION_DENIED`.
2. **Check the stream types.** Each event's `stream_type` must be on the allowlist.
3. **Validate through the domain.**
   - Load the existing stream from B's store and `Apply` the new events through the normal aggregate
     registry. This checks that the events decode and that `Transition` succeeds.
   - Then check that `OwnerIncidentID()` equals the published incident, so a peer can't write streams
     outside its incident.
4. **Append verbatim** with a new port `EventStore.AppendReplicated(ctx, incidentID, []Event)`.
   - It is idempotent: a row that exists with the same `sha256` is skipped, and one with a different hash is
     refused with `ErrConflict`, meaning the copy has diverged.
   - It upserts `aggregate_index`.
   - It adds `{"federation":{"peer":<id>,"receivedAt":<B's time>}}` to the metadata (excluded from the hash)
     and keeps A's `recorded_at`.
   - Implement it in PG, SQLite and inmem, and add conformance tests.
5. **Ack.**

**New B-local aggregate `FederatedIncident`** (`internal/core/domain/federation/federated_incident.go`).
Below, a "mirror" means an incident on B that was received from A.

*Why it is needed.* B must record some facts about a mirror that only B knows:

- which server it came from;
- whether a Kanton manager has accepted it;
- under which Kanton incident it is linked;
- whether the updates have stopped (frozen).

These facts can't go into the copied `Incident` stream. Its version numbers belong to A: if B appended
`ParentLinked` as version 12, A's next event, also version 12, would collide and replication would break.
So B keeps them in its own small stream next to the copy. The stream has the same ID as the incident and a
different stream type, the same trick `IncidentAccess` already uses.

- The stream ID is the incident ID, with stream type `FederatedIncident`, and it is `Owned`.
- It is created on B only and never replicated.
- Events: `Received{PeerID, PeerName}` (written on the first batch), `Accepted{By}`,
  `ParentLinked{ParentID}`, `ParentUnlinked`, `Frozen` (on `Withdraw` or peer revocation),
  `SourceDeleted{at}` (written by ingest when the source's `Incident.Deleted` arrives, implies frozen),
  `Discarded{By}`.
- An incident is a mirror exactly when this stream exists, and that is what the read-only check looks up.

Example: A sends the stream `Incident/7f3…` (versions 1–40) and its messages and layers, copied as they
are. B writes `FederatedIncident/7f3…` with `Received` → `Accepted` → `ParentLinked{Kanton incident}`.
Later, A's withdrawal adds `Frozen`.

**Projections and queries on B:**

- **`IncidentHandler`:**
  - Ignores `Incident.ParentLinked` and `Incident.ParentUnlinked` events that carry `federation`
    metadata, because A's own hierarchy is meaningless on B.
  - Doesn't hide the incident on an `Incident.Deleted` that carries `federation` metadata (also for the
    purge before A archives it). The copy stays visible, and `federation_status` becomes `source_deleted`
    with the date. Deleted messages, layers and features still mirror as usual.
  - Projects `FederatedIncident.ParentLinked` and `FederatedIncident.ParentUnlinked` into `parent_id`.
  - Adds read-model columns `origin_peer_id`, `origin_peer_name` and `federation_status`
    (receiving/frozen).
  - Bump its `Version()`.
  - Add migrations for PG and SQLite.
- **`HasChildren` / hierarchy SQL** (`hierarchy.go` in PG and SQLite) also considers the latest
  `FederatedIncident.ParentLinked`.
- **The hierarchy rules stay the same.** Only a single incident is published in v1; if A's incident has
  children on A, they are not included (see §5).
- **Linking** goes through the existing `requireValidParent` and `LinkIncidentParent` path, which branches
  for mirrored incidents and writes to the `FederatedIncident` stream.

**Access on B:**

- When a Kanton manager *accepts* a mirrored incident, B applies the default template to the restricted
  `IncidentAccess` stream that was created on the first batch (§8 rule 4), as `CreateIncident` does
  (`service/incident.go:140`).
- The new decorator `ReadOnlyMirrorChecker` wraps `IncidentAccessChecker` and denies every write action on
  mirrored incidents. Wire it in `stack.go` for all three stacks.
  - Services already call `requireIncidentAccess`, so commands are refused.
  - Resolver capability fields (`canWrite` and others) turn false, so the UI shows the incident read-only
    without special-casing.
- **Read-only is enforced in two layers.**
  - The decorator sits *outside* the `open_operational` allow-all short-circuit, so it applies to system
    admins too.
  - A central guard around `EventStore.Append` (§8 rule 1) refuses every append to a stream of a mirrored
    incident with a new sentinel, `shared.ErrFederatedReadOnly` (GraphQL code `FEDERATED_READ_ONLY`). This
    holds even if some command forgot an access check, and it covers background jobs too.
  - B allows only B-local actions on a mirror: linking and unlinking the parent (`FederatedIncident` stream), managing
    B-local access, accept and discard. The Kanton's *own* parent incident stays writable as usual and can
    draw on top of the child's layers that bubble up.
- **Clear marking:**
  - GraphQL `Incident.federation: FederationOrigin { peerId, peerName, status
    (RECEIVING|PAUSED|FROZEN|SOURCE_DELETED), lastReceivedAt }` is null for local incidents.
  - The UI shows a "Federated from Region Emmental" badge in the incident list, the incident header and the
    child-incident lists.
  - Layers, messages and features from a mirrored child carry the origin label in the parent's map, layer
    panel and journal.
  - Edit controls are hidden through the capability fields, and the banner shows the federation status and
    when the last update arrived.
- **Inbox:** a GraphQL query `incomingIncidents` lists mirrors that are received but not accepted. It is
  visible to `system_admin` only in v1 (§8 rule 5). Mutations:
  `acceptMirroredIncident(id, parentId?)` and `discardMirroredIncident(id)`.
- **Frozen copies** keep their data. The UI shows a banner "updates from Region Emmental stopped on …",
  or "deleted at the source on …" for `SOURCE_DELETED`. An admin on B can discard such a copy.

**"Connected servers" admin page (UI, system admins, on every server):**

- **Data:** the lists come from the `readmodel.federation_peer` and `readmodel.federation_invite`
  projections (peer ID, direction, name, URL, key fingerprint, status, verified, expiry, connected since,
  and so on). `last_seen_at` and `last_error` are operational values, kept in `federation_outbound` for the
  upstream side and in a small plain table for the downstream side. Every change an admin makes is an event
  on the `FederationPeer` stream, which is the audit trail shown on the peer page.
- **Downstream servers** (those publishing to this server):
  - The list shows name, URL, key fingerprint, status, connected since, expiry, last seen, number of
    mirrored incidents and the last error.
  - Actions:
    - **Disable/enable:** pause intake; calls are refused with `PERMISSION_DENIED`.
    - **Change expiry.**
    - **Remove:** revoke the connection and freeze its mirrors. The UI offers to discard them as well.
- **Pending invites:** list them, copy the link again, revoke them. They expire automatically.
- **Upstream servers** (those this server publishes to):
  - The list shows name, URL, status, expiry, last successful sync and active publications.
  - Actions: **disconnect**, which withdraws all publications to that server and deletes the local key
    binding.
- **Expiry:**
  - B rejects assertions from an expired peer, and the publisher on A marks the upstream as expired.
  - Both UIs show a warning badge 14 days before expiry.
- **GraphQL** (`system_admin.manage`):
  - Queries: `federationPeers(direction)`, `federationInvites`, `federationIdentity` (fingerprint, next
    rotation).
  - Mutations: `createFederationInvite`, `revokeFederationInvite`, `previewFederationInvite(link)`,
    `joinFederation(link)`, `setFederationPeerStatus`, `setFederationPeerExpiry`, `removeFederationPeer`,
    `rotateFederationKey`.
  - `joinFederation` is the server-side `Enroll` call: A's backend calls B. The browser never talks to B.

**Mixed backends (A on SQLite, B on PostgreSQL, or the reverse).** This must work, because a small region
may well run SQLite while the Kanton runs PostgreSQL, and an export from one must import into the other.
The design already avoids the biggest trap: cursors differ (`seq` on SQLite, `(xid,seq)` on PG), but they
never cross the wire. Each side keeps its own checkpoint, and resuming uses per-stream versions. The
remaining differences, and what the plan does about them:

1. **JSON is not byte-stable (the real flaw).**
   - SQLite stores `data` as TEXT exactly as written. PG `jsonb` reorders keys, drops whitespace and
     normalises numbers (`1e2` becomes `100`). An event that goes A (SQLite) → B (PG) → export → SQLite
     comes back with different bytes.
   - So `sha256` and `prev_sha256` are computed over a **canonical form**: RFC 8785 (JCS) of
     `{stream_type, stream_id, version, event_type, data, metadata}`, where `metadata` excludes the reserved
     `federation` key that B adds on receipt (otherwise B's stored event would never match A's hash again,
     and every replay would look like a divergence). A computes it on send, B recomputes it from the
     received JSON and refuses a mismatch, and B stores the JSON in whatever form its database likes.
     Re-exporting from B yields the same hash, because JCS erases the difference.
   - JCS comes from the standard library: the code already uses `encoding/json/v2`, which is on by default
     in this toolchain (Go 1.27.4), and `jsontext.Value.Canonicalize` implements RFC 8785. No third-party
     JCS library is needed.
   - Timestamps are **not** part of the hash. SQLite keeps nanoseconds, PG `timestamptz` keeps
     microseconds, so a hash over them would change after a round trip. On the wire they are protobuf
     timestamps, and B truncates on storing. Times inside the JSON data are strings and are preserved.
   - **B keeps A's `recorded_at`** in the column and records its own receipt time in
     `metadata.federation.receivedAt`. The feature-change timeline orders by `effective_at, recorded_at` and
     shows `recorded_at` as "when it was drawn", so a receipt time would reorder and mislabel mirrored
     drawings. Nothing else reads the column (verified: retention, KPI and review don't), and the Postgres
     column default `now()` is simply overridden by `AppendReplicated`.
   - The canonicalisation lives in one shared function used by the publisher, the ingest service and the
     bundle reader and writer.
   - **Decision: no protobuf message per event.** The Go event structs stay the source of truth, and the
     wire carries the JSON. Generating the models from protobuf would not fix this problem and would cost
     a lot:
     - *It doesn't fix byte stability.* The backends keep storing JSON, and `protojson` is deliberately not
       byte-stable (it even adds random whitespace). Binary protobuf isn't canonical across versions
       either. Hashing needs a canonical form in any case, and JCS is a standard with a short
       implementation.
     - *B would lose data under version skew.* If B decoded A's event into its own typed model and
       serialised it again, fields added by a newer A would be dropped, and the hash chain would break. B
       stores the received JSON as it is, so unknown fields survive, stay verifiable and re-export intact.
     - *Existing events must replay forever.* All stored events use the current `encoding/json/v2` shapes
       (typed IDs, optional pointers, `Imported` events with free-form GeoJSON). Moving them onto
       `protojson` conventions (int64 as strings, enums as names, `Struct` for free-form data) risks
       breaking old streams.
     - *It would double the domain types.* About 70 event types across 9 aggregates would need generated
       twins and mappers, since `shared.IncidentID` and friends can't live in generated code, or the
       domain layer would take on generated protobuf types, against the depguard rules.
   - **What we do instead to get the strictness:**
     1. **Event schema snapshot.** A test derives a JSON Schema for every registered event type by
        reflection and compares it with a committed `testdata/event-schema.json`. CI fails on a removed,
        renamed or retyped field, so only additive, optional changes pass. This is `buf breaking` for the
        stored contract.
     2. **Golden events.** One committed sample per event type must decode, re-encode to the same
        canonical hash and apply to its aggregate.
     3. **Integer range check.** The snapshot test also asserts that no event field can exceed 2^53,
        because JCS treats numbers as doubles.
     4. **Unknown fields are kept, unknown types are refused.** `GetSyncState` already makes A pause a
        publication when B doesn't know a (stream type, event type) pair.
   - Typed protobuf stays where input comes from outside, such as the telemetry calls in #2020. The
     replication format is internal to SitRep servers, and it already has the versioned envelope.
   - This is easy to revisit: if a non-Go consumer of events appears, generate protobuf from the JSON
     schema snapshot instead of the other way round.
2. **Characters PG refuses.** `jsonb` can't hold `\u0000`, while SQLite TEXT can. Ingest validates this
   before appending and answers `INVALID_ARGUMENT` with a reason, which makes A pause that publication
   with a visible error instead of retrying forever. Add a test with a message containing NUL.
3. **Order inside a batch.**
   - A reads in its global order, so a layer is created before the feature placed on it.
   - `AppendReplicated` must insert in the order received. In PG the batch shares one `xid` and is
     ordered by `seq`, and in SQLite by `seq`, so both keep the order.
   - The projectors on B then see causally consistent order. Add a conformance test: a batch spanning
     several streams gives the same read models on both backends.
4. **Wake-up of B's projector.** `Append` itself doesn't notify (verified): the services call
   `notifier.Notify` after the transaction commits. The ingest service does the same after each batch,
   otherwise mirrored events sit unprojected until the next local write.
5. **Locks and leadership.**
   - The publisher's leader lock reuses `ProjectorLock` on PostgreSQL (non-blocking advisory lock).
     Production SQLite wiring doesn't use the lock at all (single process, one writer), so the publisher
     simply runs there.
   - SQLite on B has a single writer, so large first syncs would block local writes. Batches are therefore
     capped (500 events or 1 MB), and each is its own transaction.
6. **Hierarchy and read-model SQL.** The `HasChildren` query and the new `FederatedIncident` lookups are
   written twice (`->>` on PG, `json_extract` on SQLite) and covered by the shared conformance suite, as
   the existing hierarchy queries are.
7. **Message counters on adoption.** B doesn't touch `incident_counters` for mirrors. "Adopt as local
   incident" and verbatim import must seed the counter with the maximum message number, on both backends.
8. **IDs.** UUIDs are lowercase hyphenated strings on the wire and in SQLite, and PG `uuid` prints the same
   form, so no conversion is needed.

**Test matrix.** The end-to-end federation test and the export/import round trip run for every pair
SQLite→SQLite, SQLite→PG and PG→SQLite (PG→PG too), the PG cases under `-tags integration` with `pgtest`.
Each case compares the resulting read models and the canonical hashes of all events.

## 5. Known gaps, handled in phase 2

- **Attachments travel as blob calls in the same protocol.** `AttachmentAdded.StorageKey` points to the
  blob store, which is not in the event log. The bytes must not go *into* events, but they can follow the
  events through the same API, the same watermarks and the same bundle.
  - *Why not bytes inside events.* Every projector handler reads every event of every stream during
    catch-up and rebuild (`store.Read` loads 100 events, then each handler filters). Multi-megabyte
    base64 events would make every rebuild, retention run and `jsonb` read slow, and would bloat the log
    that is kept for years. A separate "blob event type" would also force A to write extra events just for
    federation. `AttachmentAdded` already is the event, so it stays the event.
  - *The reference is already verifiable.* `AttachmentAdded` has `Size` and `Checksum` (`"sha256:<hex>"`,
    computed while the upload streams), so no new event fields are needed. B checks every blob against the
    event, which the event hash covers. If an old attachment has an empty checksum, B marks the blob "not
    verified against the event" (still protected by TLS and peer authentication).
  - *Calls.* `PutBlob{storage_key, sha256, size, offset, bytes, last}` sends one chunk (256 KiB, far below
    the message limits), and `GetSyncStateResponse.missing_blob_keys` lists what B still lacks. Both are
    defined in PR 1, so the wire format doesn't change later.
  - *Flow.* Events replicate first and never wait for bytes. After each `PushEvents`, A calls `GetSyncState`
    to learn the missing keys and sends them chunk by chunk. A chunk that fails is retried at the same
    offset, and a restart resumes from B's stored length. B writes to a temporary key, verifies the SHA-256
    and size on the last chunk, then commits, so a partial or wrong blob is never visible. Until a blob is
    committed, B shows "attachment is being transferred".
  - *Same storage key on B.* The key is `incidents/<incidentID>/<attachmentID>`. B stores the blob under
    A's key in its own blob store, so the events, read models and download endpoint work unchanged, and
    `DeletePrefix("incidents/<id>/")` still removes all of an incident's blobs. A key that exists with a
    different checksum is refused. Blobs with a checksum B already holds are not transferred again. In
    "copy with new IDs" mode, `Rekey` rebuilds the key from the new incident and attachment IDs.
  - *Limits.* A maximum size per blob and per incident (configurable, following the upload limit that
    already exists), bounded memory because the blobs are streamed, and a per-peer rate limit.
  - *Backends.* Both sides use the existing blob store port, which already streams
    (`Put(ctx, key, r, size, contentType)`, `Get` returns an `io.ReadSeekCloser`), so a filesystem store on
    A and a PostgreSQL store on B work together. The PostgreSQL store buffers a whole blob in memory (at
    most 25 MiB), so concurrent blob transfers are capped (for example 2 per peer). The filesystem backend
    needs a single replica, as the Helm values already say.
  - *Export and import.* The bundle carries the same `PutBlobRequest` messages after the events. The export
    dialog has an "include attachments" option with the total size shown. On import, blobs are staged,
    verified, and committed together with the event append. A failed import removes the staged blobs. In
    "copy with new IDs" mode, `Rekey` also maps storage keys, and the blob is stored under the new key.
  - *Removal.* Today the blob is deleted by the services after commit (best effort), not by projections.
    So on a mirror the ingest service must do it: for `AttachmentRemoved` and for a deleted message it
    deletes the blobs, using the key from the aggregate state. Archiving a mirror purges the prefix, as
    retention does for local incidents.
- **Actor display names:** subs from A are unknown on B. `PushEvents` carries a `directory` list of
  `{sub, name}` for the actors referenced, and B stores it in `federation_actor(peer_id, sub, name)`. Queries fall back to it
  after `users`.
  - If both servers share one IdP, the subs mean the same person.
- **Publishing a subtree:** a Region incident that has children on A would need flattening to keep the two
  levels. Defer it.
- **Telemetry (#2020)** reuses the transport, the `Authenticator` interface and the key infrastructure. Its
  `TelemetryRecording` streams join the replication allowlist once they exist.

## 6. Reusing the wire format for export and import

The replication messages (`PushEventsRequest`, later `PutBlobRequest`) are a complete, self-describing
description of an incident. An export file is the same messages written to disk.

- **Bundle format `.sitrep`:**
  - A header frame (format version, sitrep version, source instance ID, incident ID, supported event types).
  - Then length-delimited `PushEventsRequest` messages, the same protobuf messages the API uses,
    followed by the `PutBlobRequest` messages of the attachments when "include attachments" was chosen (§5).
  - Optionally zstd-compressed.
  - Signed with the instance Ed25519 key, so the origin and integrity can be checked on import.
  - The header has a reserved `encryption` field, so that sealed bundles (§7) can be added later without
    breaking the format.
- **One reader and writer pair** (`internal/adapter/outbound/federation/bundle`) wraps the frames. The
  publisher's source (`ReadIncident`) and the ingest pipeline (validate → `AppendReplicated`) are shared
  between the API and the file. Only the transport differs.

All of this is done in the UI. There are no CLI commands.

- **Export:**
  - An "Export incident" action in the incident menu, for incident owners and managers. It uses the same
    `incident.federate` action as publishing (§8 rule 5).
  - It downloads through a REST endpoint `GET /api/v2/incidents/:id/export` behind the existing cookie
    `RequireLogin`. The bundle is streamed straight from `ReadIncident`, because GraphQL doesn't suit
    binary data.
  - It is recorded as an `Exported{by, withAttachments}` event on the incident's `Publication` stream.
  - **Attachments are optional** ("include attachments", with the total size shown first), because a bundle
    can reach hundreds of MB (up to 25 MiB per attachment).
  - **Directory:** the bundle can carry the `{sub, name}` list of the actors it references, so the importing
    server shows names instead of raw IDs (the same data as `PushEvents.directory`, §5).
  - **Archived incidents** can't be exported at first: retention moves their events to the `archive_*`
    tables, and `ReadIncident` reads only the live table. Reading the archive too is a later extension.
  - **Exporting a mirror** passes the source's data on to a third party, so it is limited to system admins
    and the bundle keeps the original source in its header.
- **Import comes in two modes:**
  1. **Verbatim** (to another server, where the IDs don't exist yet). The events are appended as they are,
     and B creates new local `IncidentAccess` from the default template for the importer as owner. The result
     is a normal, **writable local incident**, not a mirror: provenance metadata is kept, but there is no
     read-only decorator. If any stream already exists, the import is refused.
  2. **Copy with new IDs** (into the same instance, or as a duplicate). Every stream ID is remapped with
     `uuid.NewSHA1(newIncidentID, oldID)`, and the IDs inside the event payloads are rewritten.
     - A domain-level `Rekey(event, mapper)` walks the decoded event structs with reflection over the typed
       IDs in `shared` (`IncidentID`, `LayerID`, `MessageID`, `DivisionID`, `SchadenplatzID`,
       `ResourceID`, …). Unit tests check every registered event type, so a new ID field can't be missed.
     - **Derived IDs are recomputed, not remapped.** `incident.MessageMapDivisionID(incidentID)` and
       `feature.DeriveID(incidentID, clientKey)` are computed from the incident ID, and the code looks the
       message-map division up by that derivation. A generic remap would give the copy a division ID that
       the lookup never finds. So `Rekey` re-derives these IDs with the same functions and the new incident
       ID, and a test checks the lookup on a copied incident.
     - Message numbers stay the same. The incident counter is seeded with the maximum number, as
       `00004_import.go` does.
     - **Provenance** (source instance, bundle ID, time of import) goes into the event metadata in the
       reserved `federation` key, outside the hash, as for replicated events.
- **Adopting a mirror on B** (for example after A goes offline for good) is the same copy-with-new-IDs or
  verbatim import, done in-process from the frozen mirror's streams.
- **The import wizard in the UI** ("Import incident" next to "New incident") is for system admins only in
  v1 (§8 rule 5).
  1. **Upload** with `POST /api/v2/incidents/import` (multipart). The bundle is staged in a temporary file
     in a configurable staging directory (default: the OS temp directory), and the request returns an import
     ID. It is *not* staged in the blob store: that store only accepts keys of the form
     `incidents/<uuid>/<uuid>`, and the filesystem backend is confined to one directory.
     - **Size limits.** The example ingress value is `proxy-body-size: 30m`, so a bundle with attachments
       would fail there. The docs state the limit and the setting to raise. Beyond that, the UI uploads the
       bundle in chunks (a resumable `PUT` by offset, like `PutBlob`), and the export dialog warns when the
       size exceeds the default limit.
  2. **Preview** with GraphQL `incidentImportPreview(id)`. The server reads the whole file once. It shows
     the incident name, source server and signature status (valid and from a known peer, valid but unknown,
     or invalid), the time span, counts (messages, layers, features, resources), whether the IDs already
     exist here, and any event types this server doesn't know (the import is then refused with an "upgrade
     this server" message).
  3. **Confirm** with `confirmIncidentImport(id, mode: VERBATIM|COPY, parentId?)`.
     - `VERBATIM` is disabled when IDs collide, so the UI suggests `COPY`.
     - It runs the same ingest validation as replication, so a tampered file fails the same way a malicious
       peer would.
     - **Same resumable path as replication.** The import is "replication from a file": it appends in
       batches into an incident that has a restricted `IncidentAccess` stream without grants (hidden from
       every list), and the final step applies the default template and makes the importer owner. A crash or
       failure halfway leaves a hidden partial incident that a retry completes using the same watermarks, or
       that an admin can remove. It never shows half an incident. This also avoids one long write
       transaction blocking SQLite for the whole import.
     - The staged file is deleted afterwards, or after 24 h.
  4. **Attachments are validated like uploads.** The HTTP upload sniffs the content type and enforces the
     25 MiB limit, and a blob from a bundle (or from a peer) bypasses that path. So the blob ingest applies
     the same domain allowlist and size cap as `AttachmentAdded` validation, in addition to the checksum.
- **"Adopt as local incident"** on a frozen mirror uses the same confirm step. Its source is the mirror's
  streams instead of an upload.
- **A verbatim import is a fork.** The importing server continues the same streams, and the source doesn't
  know about it. If both servers later publish the incident to the same upstream, the second one is refused
  (§4, ingest step 1). `COPY` avoids that, and is the default in the wizard unless the admin says it is a
  restore.

## 7. Ideas taken from the Signal Messenger protocol

Signal solves a different problem: end-to-end secrecy between devices that are often offline, through a
server nobody trusts. Here B *must* read the events in plain text to project them, and both servers are
online. So the Double Ratchet (encrypting each message with a new key) and X3DH prekeys (key agreement
while the other side is offline) bring nothing that TLS 1.3 doesn't already give, and they would add
per-peer session state. Four other Signal ideas do fit:

1. **Safety numbers (out-of-band verification).**
   - Both "Connected servers" pages show a short *connection code* for each peer: 60 digits in groups of
     five, as Signal does, computed as `SHA-512(sort(rootkey_A, rootkey_B) ‖ ids)`, where the root key is the key at enrollment,
     so that signed rotations don't change the code.
   - After joining, the two admins compare it over the phone and click "Mark as verified", stored as
     `verified_at`.
   - Until then the peer is "unverified", which is allowed but shown with a badge. This protects against an
     invite link that was intercepted or swapped on the way, and the invite's `cnf.kid` alone can't.
   - As with linking a Signal device, the invite is also shown as a QR code, and the connection code can be
     scanned instead of read aloud when both admins are in the same room.
2. **Identity-key changes are visible ("safety number changed").**
   - The key is trusted on first use at enrollment.
   - A rotation through `RotateKey` must be signed by the previous key. The chain is kept in
     the peer's `KeyRotated` events, each carrying the previous key's signature, and the connection code
     then stays the same.
   - Any key change without that signature is refused. This covers a re-enrollment under the same name or
     a server rebuilt with a new key.
   - The admin must accept the change explicitly. The peer then drops back to "unverified" and the UI warns
     loudly.
3. **Sealed bundles for offline transport (deferred past the first release).** An export would be
   encrypted for one peer's public key with HPKE (X25519 + ChaCha20-Poly1305), the same idea as Signal's
   sealed messages, with an X25519 key per instance. The first release exports plain bundles, signed by
   the sender. The bundle header already reserves the `encryption` field.
4. **Forward secrecy and short-lived credentials.**
   - TLS 1.3 sessions with ephemeral keys already give forward secrecy on the wire. Keep the minimum at TLS
     1.2 with ECDHE suites only, and recommend TLS 1.3 in the docs.
   - Authentication assertions last ≤ 5 min with a clock-skew leeway of 60 s, in the spirit of Signal's
     short-lived credentials, so a leaked token is worth little. The `jti` is replay-checked per process
     only (best effort), because a shared single-use store across replicas isn't worth the cost when TLS
     already protects the token in transit.

Related idea, not from Signal: **hash-chained events.**

- Each replicated event carries `prev_sha256` (the hash of the previous version in its stream), and every
  `PushEventsResponse` carries the head hash that B verified.
- B can then prove that it holds A's log complete and unaltered, and A can show what B confirmed it
  received. This matters for a situation log that may serve as evidence later.
- It is cheap because the `sha256` per event is already in the plan.

## 8. Review findings (checked against the code)

Corrections already applied above: JCS from the standard library, hash excluding the `federation` metadata,
A's `recorded_at` kept, the notifier called by the ingest service, no new `AttachmentAdded` fields, blob
cleanup done by ingest, dispatch before Echo, `Publication` as one stream per incident, root-key
connection code. The new rules below came from the same review.

1. **One central read-only guard, not a check in every command.** A decorator around
   `EventStore.Append` refuses any append to a stream whose owning incident is a mirror, with
   `ErrFederatedReadOnly`. The exceptions are `AppendReplicated` (the ingest path), the `FederatedIncident`
   stream and the B-local `IncidentAccess` stream. Every aggregate is `Owned`, so one choke point covers
   Incident, Message, Layer, Feature, Schadenplatz, Resource and attachments, including future ones. The
   `ReadOnlyMirrorChecker` stays only to make the `canWrite` fields false. This replaces the "every service
   command checks the `MirrorRegistry`" rule in §4.
2. **Background jobs must skip mirrors.** Without the rule they would corrupt the copy, because B would
   write versions that A writes too, and the next replicated event would hit `ErrConflict`:
   - auto-close (`service/retention.go`, appends `Closed` as actor `retention`),
   - the review backfill (`ReviewSummarised` on closed incidents, hourly, plus the CLI command),
   - auto-archive and the purge `Deleted`.
   The guard in rule 1 stops the writes, and the jobs' candidate queries exclude mirrors so they don't
   fail every hour.
3. **Archiving mirrors.** `Append` has no check against `archived_incidents`, so if B archived a mirror
   while A still published, A's next sync (empty watermarks) would resend the whole history and bring the
   incident back. Rules: mirrors are exempt from auto-archive until they are discarded, and the ingest
   service refuses any incident listed in `archived_incidents`.
4. **Visibility before acceptance.** Verified: an incident without an `IncidentAccess` stream is *listed*
   to every user (only `restricted` incidents are hidden), while its contents are denied, and system admins
   have no bypass. So on the first batch B also writes `AccessInitialized{Mode: restricted}` with no
   grants, which hides the incident from all lists. The inbox shows the header (name, origin, counts) from
   the federation read model, not through incident access. Accepting applies the default template, as
   `CreateIncident` does.
5. **Fewer new RBAC actions.** One new incident action, `incident.federate`, covers publishing and
   exporting (both send data out of the server). Accepting, discarding and importing are `system_admin`
   in v1. The earlier `federation.accept`, `incident.export` and `incident.import` actions are dropped.
6. **Source deletion must not hide the copy (decided).** A deletes an incident (manually, or by
   auto-archive after `Deleted{Purge}`), and that event replicates. Without a rule, B's projection would
   set `is_deleted` and the Kanton would lose its copy because of the Region's retention policy. So the
   copy stays visible and read-only, marked `SOURCE_DELETED` with the date, and an admin on B can discard
   it (see §4, "Projections and queries on B").
7. **Per-peer limits.** A maximum number of mirrored incidents per peer, request-rate and batch-size limits
   in the interceptor, and the existing size limits for blobs. The first batch of an incident also puts
   its data on B before anyone accepted it, so quotas matter.
8. **What leaves the server.** The publish and export dialogs list what is sent: all messages with author
   and editor identifiers, positions, layers, attachments. It is personal data going to another
   organisation, so the admin must confirm it knowingly.
9. **Outbound calls from the admin UI** (`joinFederation(link)`) are an SSRF vector for an admin-supplied
   URL: require `https`, and refuse loopback, link-local and metadata addresses unless a config option
   allows private ranges (civil-protection networks are often private). The outbound clients in this code
   base have no CA option and use the system trust store, so an internal CA is configured with
   `SSL_CERT_FILE`, which the docs mention.
10. **Deployment facts.** The Helm chart is in this repo (`helm/`), with a generic Ingress built from
    values and no `appProtocol` on the Service. The per-environment values live in `../sitrep-gitops`, and
    the ingress class and annotations there "depend on the target cluster". Plain HTTP serves HTTP/1.1
    only, and TLS (static or autocert) negotiates h2. There are no read or write timeouts on the server.
11. **Schema snapshot without a new dependency.** Walk the registered event structs with `reflect` and write
    field names, JSON names, kinds and optionality to the committed file, instead of adding a JSON Schema
    library.

12. **Unary instead of streaming (decided).** A bidirectional stream would need HTTP/2 to the pod, a second
    Ingress with a gRPC backend protocol, heartbeats against proxy timeouts, stream takeover when a
    connection hangs, and a periodic peer re-check. Event rates in this application are low, so unary
    batches give the same latency in practice, work through any proxy, keep B stateless, and authenticate
    every call.

**Decisions made in review:** unary transport, only the sealed (HPKE) bundles deferred, and a source delete
keeps the copy (rule 6).

## Implementation order (separate PRs)

1. **Transport:** Buf/Connect setup with the full service definition (including the blob calls), dispatch
   before Echo, the optional h2c setting and the auth interceptor skeleton. Update the #2020 doc to match.
2. **Key infrastructure:** `internal/platform/keys`, the plain `federation_key` table (PG, SQLite and
   inmem), the `FederationIdentity` aggregate for the public key history, automatic creation on startup
   (with the replica race handling), automatic rotation, and the optional encryption config.
3. **Peering:** the `FederationPeer` aggregate, its projection, queries and state DTOs for all three
   stacks, the `Enroll` and `RotateKey` RPCs, the per-call peer authenticator (aggregate load), the GraphQL admin API, and the "Connected servers" admin page (invite, join with preview,
   list, disable, expire, remove, history). Also the connection code with "mark as verified", the
   signed key chain in `KeyRotated` and the key-change warning (§7).
4. **Event store ports:** `ReadIncident` and `AppendReplicated` with conformance tests on inmem, SQLite and
   PG. Also the shared canonical-hash function (JCS), the event schema snapshot test and the golden events
   (§4, "Mixed backends"), with the canonical hash table tests. PR 5 adds `FuzzIngestEvent` and the
   convergence test, and PR 7 adds `FuzzBundleReader` and the `Rekey` property test.
5. **Receiving on B:** the `FederatedIncident` aggregate, the ingest service and the `GetSyncState`,
   `PushEvents` and `Withdraw` handlers, the projection and hierarchy changes (including `source_deleted`),
   the central `Append` guard and `ReadOnlyMirrorChecker`, the skip-mirrors rule in auto-close, review
   backfill and retention, the restricted access stream on the first batch, per-peer limits, and the inbox
   UI.
6. **Publishing on A:** the `Publication` aggregate, the `incident.federate` action, the publisher worker,
   the publish UI and the status display.
7. **Export and import:** the bundle reader and writer, the REST export endpoint and the chunked upload endpoint with temp-file staging, the resumable
   import into a hidden incident, blob validation like uploads, the GraphQL
   preview and confirm, `Rekey`, and the UI export action and the import wizard. Sealed (HPKE) bundles are
   deferred (§7). This PR depends only on PR 4 and the protos from PR 1, so it can land **before** PRs 5
   and 6 to test the event-copy pipeline early.
8. **Attachments and actor names:** the `PutBlob` handler and the missing-blob list in `GetSyncState` (the
   RPCs exist since PR 1), capped concurrent transfers, blob cleanup in ingest, the "include attachments"
   export option, and the actor directory (§5). Until this lands, the export dialog says that attachments
   are not included, and B shows mirrored attachments as "not transferred".

Each PR updates `docs/development/` (a new `Federation.md`, plus `Backend Architecture.md`). Changes visible
to administrators go to `../sitrep.ch/content/docs/` in the same piece of work: the config keys, the
"Connected servers" page, export and import, `SSL_CERT_FILE` for an internal CA, the optional h2c setting
for native gRPC clients, and the publish and accept flow.

**Critical files:**

- `server/server.go`, `server/tls.go`, new `server/grpc.go`
- `internal/cli/serve.go` and `internal/cli/stack.go` (all 3 stacks); no new CLI commands
- `ui/`: the "Connected servers" admin page, the publish action, the inbox, the federated badges and
  banners, and the export action and import wizard
- `internal/core/port/outbound/ports.go` (EventStore), `internal/core/port/outbound/access.go`
- `internal/adapter/outbound/eventstore/{postgres,sqlite,inmem}/eventstore.go` and `.../hierarchy.go`
- `internal/adapter/outbound/eventstore/{postgres,sqlite}/projection/incident.go` and `access.go`, plus a
  new `federation.go` handler (and the inmem one), registered in all three stacks
- `internal/core/domain/federation/` (`Publication`, `FederatedIncident`, `FederationPeer`,
  `FederationIdentity`) and `internal/platform/keys`
- `internal/adapter/outbound/conformance/`
- `internal/core/service/incident.go` (`requireValidParent`, `LinkIncidentParent`) and `factory.go`
- `internal/platform/identity/context.go`
- `migrations/postgres/` and `migrations/sqlite/` (kept in sync)
- `api/schema.graphql`, plus new `api/proto/sitrep/federation/v1/federation.proto`

## Verification

- **Domain tests:** `Publication` and `FederatedIncident` transitions.
- **Conformance:** `AppendReplicated` (idempotent replay, rejects a changed hash, upserts the index) and
  `ReadIncident` on inmem, SQLite and PG (`go test -tags integration ./internal/adapter/outbound/conformance/`).
- **Service tests (inmem):** validation in the ingest service.
  - A foreign stream outside the incident is refused.
  - `IncidentAccess` is refused.
  - A replayed batch is a no-op.
  - After `proj.CatchUp`, the mirrored incident, messages and layers appear in read models, and they bubble
    up under the linked parent.
- **Event schema contract:** the snapshot test fails when a registered event gains a breaking change. The
  golden events decode, re-encode to the same canonical hash and apply. No event field exceeds 2^53.
- **Fuzz and property tests.** They go where untrusted input or reflection is involved. They use Go's
  native `*testing.F`, so the committed seed corpus (the golden events) runs as a normal unit test in
  `go test ./...`.
  1. **`FuzzIngestEvent`** (one target for ingest validation and `Transition`): arbitrary frames and
     arbitrary JSON, fed to every registered event type.
     - It must return an error, never panic.
     - It must never accept a stream type outside the allowlist or an `OwnerIncidentID()` other than the
       published incident.
     - This is the peer-facing security boundary, so a malicious or buggy peer is the threat model.
  2. **`FuzzBundleReader`** (kept small): truncated, bit-flipped or oversized `.sitrep` files.
     - No panic, no signature bypass.
     - Bounded memory: hard limits on frame size, event count and decompressed size (decompression bombs),
       plus a few hand-written bad files.
  3. **`Rekey` property test:** fill every registered event with random UUIDs by reflection, rekey it, and
     assert that no old ID occurs anywhere in the encoded JSON and that the event still decodes and applies.
     This catches a new ID field or an ID hidden in a map or slice.
  4. **Convergence test** (stateful, e.g. with `pgregory.net/rapid`):
     - Random commands run on A's inmem stack.
     - Replication to B uses random batch sizes, dropped connections, replayed and duplicated batches.
     - After a final sync, B's read models and canonical hashes equal A's, and a replay changes nothing.
     - This is the test for the core promise of idempotent, convergent replication.
  - **Where they run.** Normal CI runs the seed corpus only, so it stays fast and deterministic. There is
    no scheduled fuzz job: a developer runs `go test -fuzz` for a few minutes when touching these parsers,
    and commits any finding under `testdata/fuzz/` as a regression case.
  - **Canonical hash:** table cases cover the wrapper (key order, whitespace, number forms, the excluded
    `federation` metadata key, a change to any single field or to `prev_sha256` fails verification), since
    the standard library implements the canonicalisation itself.
  - **PostgreSQL is not fuzzed.** Instead, one integration test inserts a few thousand random JSON values
    into `jsonb` and into SQLite, reads them back, and asserts equal canonical hashes (`-tags integration`).
- **Attachment tests:**
  - A blob with a wrong hash or size is refused and never becomes visible.
  - A failed chunk is retried and the blob resumes at the right offset and completes.
  - A blob with a known hash is not transferred again.
  - A filesystem store on A and a PostgreSQL store on B give the same download.
  - A table of bad chunk sequences (wrong offsets, sizes beyond the limit, out-of-order or repeated
    chunks) is refused without exceeding the memory bound.
  - Export with attachments, then import (verbatim and copy), shows every attachment, including under the
    new storage keys.
  - A blob with a disallowed content type or above the size cap is refused, also when it comes from a
    bundle or a peer.
- **Mixed-backend matrix:** the end-to-end and export/import tests below also run SQLite→PG and PG→SQLite
  (`-tags integration`). They assert identical read models and identical canonical hashes. Further tests
  cover a NUL character in a message, a batch spanning several streams, and a `jsonb` round trip that
  changes key order and number format.
- **End-to-end test** with two in-process servers on inmem stacks over `httptest` (HTTP/1.1, and HTTP/2
  once):
  invite → join → publish → mutate on A → state appears on B → withdraw → B frozen and read-only
  (`canWrite=false`).
- **Manual check:** two `go run .` instances on different ports with SQLite.
  - Create an invite in B's admin UI and paste it into A's "Connect to upstream server". Check that both
    "Connected servers" lists show the peer.
  - Publish in the UI and watch the Kanton incident show the Region's layers, marked as federated.
  - Disable or expire the peer on B and check that A shows the error.
  - Check gRPC and the UI on one port with `grpcurl -plaintext` (h2c) and in a browser at the same time.
- **Export/import round trip (inmem and SQLite):**
  - Export, then import verbatim into a fresh stack: the read models match the source.
  - After a copy import, the message-map division and the feature lookups work on the copy (derived IDs
    are re-derived), and the copy keeps working when new messages and features are added.
  - An import that is interrupted halfway is invisible in every list, and a retry completes it without
    duplicates.
  - A bundle with an unknown event type is refused in the preview, and exporting an archived incident gives
    a clear "archived" error.
  - Import a copy into the same stack: there are two independent incidents, and every ID is remapped
    (`Rekey` coverage test over all registered events).
  - A tampered bundle fails signature or validation.
- **Review-rule tests (§8):**
  - Every command and background job (auto-close, review backfill, retention) that targets a mirror is
    refused by the `Append` guard, and the jobs' candidate queries skip mirrors.
  - An incident listed in `archived_incidents` is refused by ingest, and a mirror isn't auto-archived.
  - A mirror without grants is absent from every user's incident list, including system admins', yet shows
    in the inbox, and becomes visible to the default-template users after acceptance.
  - A source `Incident.Deleted` leaves the copy visible and read-only with `SOURCE_DELETED`.
  - A mirror can't be published onward, and the per-peer limits reject excess incidents and oversized
    batches.
  - `AppendReplicated` keeps A's `recorded_at`, and the event hash is unchanged by the `federation`
    metadata.
- **Peer lifecycle tests:**
  - Domain tests for every `FederationPeer` transition, including expiry computed from the passed-in
    `now`.
  - Two concurrent enrollments with one invite: exactly one succeeds, the other gets `ErrConflict`.
  - A disabled or removed peer is refused on its very next call, even while the projector is stopped or
    rebuilding.
  - A rebuild of `readmodel.federation` (bumped `Version()`) doesn't affect authentication.
  - Two replicas starting at once create exactly one active key, and the loser leaves no orphan row.
  - The peer page history lists every admin action with the actor.
- **Key-trust tests:**
  - A rotation signed by the previous key keeps the peer verified.
  - An unsigned key change is refused and flags the peer as unverified.
  - The connection code is identical on both sides.
  - A broken `prev_sha256` chain is rejected.
- Run the gates: `golangci-lint fmt ./...`, `golangci-lint run ./...`, `go test -race ./...` and
  `go test -tags integration ./...`.
