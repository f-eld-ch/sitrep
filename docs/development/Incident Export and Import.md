# Incident Export and Import

An incident can be exported as a `.sitrep` bundle and imported on this or another server. This page
describes how it works and where the code is. Administrator and user documentation lives on
<https://sitrep.ch/docs/>.

The feature is behind the Flipt flag `incident-export-import` in the UI. The backend has no flag.

## What a bundle is

A bundle holds the events of all streams of one incident and, optionally, its attachments. It is
produced by `GET /api/v2/incidents/:id/export?attachments=true` and read by the import.

```
"SITREPB" + 1 flag byte (bit 0: the rest is zstd-compressed)
then length-delimited BundleFrame messages: header, event batches, blob chunks, trailer
```

- The format is the protobuf package `sitrep.transfer.v1` ([api/proto](../../api/proto)). Generated code is in
  `internal/gen` and is committed; regenerate it with `go generate ./internal/gen/...`.
- The codec is [internal/adapter/outbound/transfer/bundle](../../internal/adapter/outbound/transfer/bundle).
  A reader treats the input as untrusted: it checks every event hash and the hash chain of each stream,
  that streams start at version 1 without gaps, that blobs match their checksum, that the trailer agrees with
  what was read, and it enforces size limits. A cut-off or altered bundle fails.
- Bundles are neither signed nor encrypted yet. The header reserves fields for both.

### Canonical event hash

PostgreSQL `jsonb` rewrites JSON (key order, whitespace, number forms) and SQLite keeps it as written, so an
event cannot be compared byte by byte between servers. `eventsourcing.CanonicalHash` hashes RFC 8785 (JCS)
canonical JSON of `{stream type, stream ID, version, event type, data, metadata}`. Timestamps are not
hashed (SQLite keeps nanoseconds, PostgreSQL microseconds). The metadata key `origin` is excluded, so
provenance added on import does not change the hash. The conformance suite checks that random JSON hashes alike
on all backends.

### Event catalog and the stored contract

`internal/core/domain/eventcatalog` lists every aggregate and event type. Two tests guard the persisted
event shapes, because exported bundles and stored events must keep decoding:

- `testdata/event-schema.json` is a snapshot of every event field. A removed, renamed or retyped field fails
  the test. Run `go test ./internal/core/domain/eventcatalog -update` after a deliberate, additive change and
  review the diff.
- `testdata/golden-events.json` holds one sample per event type, which must decode, apply and re-encode.
- No event field may hold a 64-bit value above 2^53 (JCS treats numbers as doubles). A field that is
  allowed to be large must be listed in the test with the reason.

A new aggregate must be added to the catalog. Only content streams travel (`Incident`, `Message`, `Layer`,
`Feature`, `Schadenplatz`, `Resource`); access streams and the audit stream stay on the server.

## Export

`TransferService.ExportIncident` checks the `incident.export` action (owners and managers; on an open
incident it is gated like delete), scans the events once for event types and attachments, records an
`Exported` event on the `IncidentTransfer` audit stream, and streams the bundle. The audit event is written
before the first byte leaves because data that left cannot be taken back.

The REST handler sends the headers with the first byte, so an error before that has a proper status. A failure
after streaming started aborts the connection, so the client sees a broken download.

## Import

Import is for system administrators (`system_admin.manage`) and runs in four steps:

1. **Upload.** `beginIncidentImport` returns an ID. The file goes to
   `PUT /api/v2/incidents/import/:id?offset=N` in chunks (header `X-Sitrep-Upload: 1`). A chunk that does not
   continue the file gets 409 with the current size, which is how an upload resumes. The file is staged on
   disk (`import.staging-dir`, limit `import.max-size`) next to a JSON manifest.
2. **Preview.** `previewIncidentImport` reads the whole file once and reports counts, time span, whether the
   incident already exists, and event types this server does not know (the import is refused for those).
3. **Confirm.** `confirmIncidentImport` starts a background job and returns at once; the UI polls
   `incidentImportStatus`.
4. **Result.** The incident turns visible.

### Modes and time shift

- `VERBATIM` keeps every ID. It is refused where the incident exists. A verbatim import is a fork: both
  servers continue the same streams.
- `COPY` gives everything new IDs (`transform.Rekeyer`: `uuid.NewSHA1(newIncident, oldID)`, the message map
  division is re-derived, storage keys are rebuilt). The mapping is a pure function, so a retry gives the same
  IDs. Decoding is strict, so a bundle from a newer version fails instead of silently losing fields.
- A copy may shift all times (`transform.Retimer`): the newest entry moves to now or to a chosen time, optionally
  by whole days in the server time zone so clock times survive daylight saving. Envelope times and times in
  payloads both move; free text and GeoJSON properties do not.

### Hidden import

The job first creates a restricted access stream with no owner and no grants (`InitializeHidden`), so the
incident is in no list. It then appends events in batches (`AppendReplicated`, each batch its own
transaction) and finishes in one transaction: it seeds the message counter, makes the importer the owner,
applies the default access template, removes a parent link that points to another server and writes the audit
event. A failure leaves an invisible partial incident; confirming again resumes it by comparing the canonical
hashes of what was already written and skipping those events. A divergent event fails with `IMPORT_EXISTS`.

A parent chosen in the dialog is linked after that transaction through `IncidentService.LinkImportedIncident`,
which does not check the importer against the child because the access read model has not caught up yet.

### Attachments

Blobs follow the events in the bundle. Each blob is verified against its checksum by the reader, sniffed for
its content type and accepted only if the type is allowed for uploads (`shared.IsAllowedAttachmentType`) and the
size is within the limit. A blob that fails these checks is skipped with a warning; the import continues.

### Waiting for the read models

When everything is written, the job enters its own state `PROJECTING` and waits until the projector has applied what
it wrote (`outbound.ProjectionProgress`, answered from the projection checkpoints, so it is also right when another pod
runs the projector). Only then is the import `DONE`. The projector works in order and the importer's ownership is the
last thing written, so the incident appears in the list with all of its content. If the projector does not catch up
within five minutes the import still ends as done, with a note. The UI fetches the incident list again when an import
turns done; before, the list view kept the copy it had fetched before the incident existed.

### Provenance

Imported events carry `metadata.origin = {kind: "import", bundle, sourceInstance, mode, shiftSeconds, at}`.

## Operating notes

- Staged uploads and manifests are removed after 24 hours. At startup, imports that were running when the
  server stopped become `INTERRUPTED` and can be continued.
- Uploads are kept in a local directory. With more than one replica, use a shared volume or make requests of one
  upload reach the same pod.
- The example ingress allows 30 MB request bodies. The UI sends 8 MiB chunks, so the limit only matters for the
  chunk size.
- Bundles name the server that wrote them by the domain of `public-url` (environment `SITREP_PUBLIC_URL`, Helm
  `publicUrl`, which defaults to the first ingress host). Without it the host name is used, which the importing server
  cannot make sense of. The same address will identify the server in connections between servers.

## Tests

- Bundle codec: `internal/adapter/outbound/transfer/bundle` (round trips, tampering, limits, a fuzz target).
- Transforms: `internal/core/domain/eventcatalog/transform` (every registered event type is covered).
- Store behaviour on all backends: `internal/adapter/outbound/conformance` (`EventTransfer`).
- Services: `internal/core/service/transfer_test.go`, `import_test.go` (verbatim, copy, shift, interrupted
  import, tampered bundle, disallowed attachment).
- Whole stacks: `internal/cli/transfer_stack_test.go` (SQLite to SQLite) and, with `-tags integration`,
  PostgreSQL to SQLite and SQLite to PostgreSQL.

## The signing key of the server

On first start the server creates an Ed25519 key it will sign with (`internal/core/service/instance_key.go`).
Exports are signed with it, and imports verify the signature.

- The private key lives in the plain table `instance_key`, not in events, because a private key must be
  destroyable once rotated and the event log is kept for years. It is sealed with AES-256-GCM when
  `signing-key-encryption-key` is set (Helm `secrets.signingKeyEncryptionKey`), and stored in the clear otherwise
  (the server logs a warning). Turning encryption on later encrypts the existing key. A key that cannot be
  decrypted stops the server from starting: it must never silently make itself a new identity.
- The public half and its history are events on the `InstanceIdentity` stream (`KeyCreated`, `KeyRetired`). The key
  ID is the JWK thumbprint (RFC 7638), which is also the fingerprint people compare.
- A unique index allows one active key, so replicas that start together end up with one key. A start that stopped
  between storing the key and recording its public half is repaired on the next start.
- The public keys are published at `/.well-known/jwks.json` (a JWK Set, no login needed), so what the server signs
  can be verified by anyone who can reach it.

### Signed bundles

The writer hashes every frame before the trailer (length prefix and bytes, so the header, every event, every blob
chunk and with them every checksum) and signs `"sitrep-bundle-v1\0" + digest`. The header names the key (`signing_key_id`),
the trailer carries the signature. The reader recomputes the digest and refuses a bundle whose signature was stripped,
planted, or made with another key than the header names.

The import preview verifies the signature against the key of the server named in the header (`source_instance_id`, the
domain of its `public-url`):

- A bundle from this very server is checked against its own keys, without the network.
- Otherwise the server is asked for `https://<domain>/.well-known/jwks.json` (`keydirectory`). The address comes from a file,
  so it is untrusted input: https only, no redirects, addresses in private, loopback, link-local and carrier-grade NAT ranges
  are refused on the connection that is made (so a name that resolves there is refused too), a 5 second timeout, a 64 KiB
  answer, a short cache. `key-discovery-allow-private` (Helm: none yet, use `extraEnv`) also allows private addresses and
  plain http, for private networks and development.
- The key ID must be the thumbprint of the published key, so a server cannot publish one key under another key's ID.

The preview is not the last word: when the import job starts, it reads the staged file again and checks the signature again
before it writes anything. It fails (`IMPORT_INVALID`) if the signature no longer matches, if a signature that was verified at the
preview cannot be verified now, or if the file is not the one that was previewed (the digest of what was signed is kept with the
preview). A signature that could not be verified at the preview and still cannot be is accepted, because the person saw that.
The cost is a second read of the file before the import.

The outcome is `NONE`, `VERIFIED`, `UNVERIFIABLE` (the key could not be fetched: the bundle may be fine, its origin is not
established) or `INVALID`. `INVALID` refuses the import before a preview exists. `VERIFIED` proves that the file was
written by whoever controls that domain and was not changed; whether to trust that domain is still a decision for a
person, which is why the preview shows the domain and the key fingerprint.
