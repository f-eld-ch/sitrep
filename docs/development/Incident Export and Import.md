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
- Bundles are signed (see [Signed bundles](#signed-bundles)). Encryption is reserved: the header has an `encryption`
  field, and a reader refuses a bundle that sets it.

## File format

The [protobuf file](../../api/proto/sitrep/transfer/v1/transfer.proto) is the reference for field names and numbers.
This section explains how the pieces fit together.

### Layout

```
offset 0   "SITREPB"                      7 bytes, identifies the file
offset 7   flags                          1 byte; bit 0 = everything after it is one zstd stream
offset 8   frame, frame, frame, ...       until the end of the file

frame      uvarint length N, then N bytes of a protobuf BundleFrame
```

A reader refuses a file that does not start with the magic, sets a flag it does not know (`IMPORT_UNSUPPORTED`), or ends
before the trailer (cut off). A `BundleFrame` holds exactly one of four things, in this order:

| Frame | How many | Content |
| --- | --- | --- |
| `header` | exactly one, first | What the bundle is and where it came from |
| `events` | any number | A batch of events (the writer sends 500 events or about 1 MiB per frame) |
| `blob` | any number (the writer sends them after the events) | One chunk of an attachment (256 KiB per frame) |
| `trailer` | exactly one, last | Counts, the head of every stream, and the signature. Nothing may follow it |

### Header

| Field | Meaning |
| --- | --- |
| `format_version` | Layout version, `1`. A reader that does not know the version refuses the file |
| `sitrep_version` | Version of the server that wrote it (informational) |
| `source_instance_id` | The writing server, by the domain of its `public-url`; also where its signing keys are looked up |
| `incident_id` | The incident, as UUID text |
| `event_types` | Every `StreamType/EventType` the bundle uses, so a reader can refuse types it does not know before it decodes a single event |
| `exported_at`, `includes_attachments` | When, and whether the file holds attachments |
| `signing_key_id` | The key the bundle is signed with; empty for an unsigned bundle |
| `encryption` | Reserved, must be empty |
| field 8 | Reserved; it was a placeholder for the signature, which is in the trailer now |

### Events

An `Event` is one persisted event of one stream, as it was stored:

| Field | Meaning |
| --- | --- |
| `stream_type`, `stream_id`, `version` | Which stream, and the position in it. Versions start at 1 |
| `event_type` | The unqualified event name (names repeat across aggregates; the pair with `stream_type` is unique) |
| `data_json`, `metadata_json` | The payload and the metadata as JSON, equivalent to what the source stored but not necessarily byte for byte (PostgreSQL rewrites `jsonb`) |
| `occurred_at`, `recorded_at` | When it happened and when the source recorded it |
| `sha256` | The [canonical hash](#canonical-event-hash) of the event |
| `chain_sha256` | `SHA-256(previous chain hash || sha256)`; the previous chain hash of version 1 is 32 zero bytes |

The chain makes the last event of a stream vouch for every event before it. The trailer lists that head per stream, so a
bundle from which an event was removed, changed or reordered does not match its own trailer.

Rules a reader enforces: each stream starts at version 1 and has no gap; `sha256` and `chain_sha256` are recomputed and must
match. The writer sends events in commit order, which an importer relies on to write them in the order they were made. A
bundle always holds whole streams, and only content streams (`Incident`, `Message`, `Layer`, `Feature`, `Schadenplatz`,
`Resource`) are exported; the import refuses any other stream type.

### Blobs

An attachment is sent as one or more `BlobChunk` frames. Every chunk repeats `storage_key` (the key in the blob store,
`incidents/<incidentID>/<attachmentID>`), `content_type`, the total `size` and the hex `sha256` of the whole blob, and
adds its `offset`, its `data` and `last`. Chunks of one blob are consecutive, start at offset 0, are contiguous, and
the last one ends exactly at `size`. The reader checks the SHA-256 while the bytes stream through and fails the read
instead of reporting the end if it does not match, so a consumer that stores the bytes aborts on corrupt content. An empty
`sha256` means the source recorded none, and the content cannot be verified.

### Trailer

| Field | Meaning |
| --- | --- |
| `event_count`, `blob_count` | Must equal what was read |
| `heads` | One `StreamHead` per stream (type, id, last version, chain hash), sorted by type and id. Must equal what was read |
| `signature` | Set exactly when the header names a signing key: `key_id`, `algorithm` (`Ed25519`), `value`. See [Signed bundles](#signed-bundles) |

### Limits

A reader treats the file as untrusted and stops at a limit (`IMPORT_INVALID`): a frame larger than 8 MiB, more than
2,000,000 events, or more than 8 GiB after decompression (a guard against decompression bombs). The upload itself is
limited by `import.max-size`.

### Compatibility

- A change that adds optional protobuf fields is compatible: older readers ignore what they do not know, and the signature
  still verifies because it covers the bytes as written.
- A change to the layout that older readers cannot handle needs a new `format_version`.
- Event types are versioned by the schema snapshot test (see [Event catalog](#event-catalog-and-the-stored-contract)); a
  bundle that uses an event type this server does not know is refused in the preview with `IMPORT_UNSUPPORTED`.

### Reading and writing in code

```go
w, _ := bundle.Codec{}.NewWriter(out, true)  // true: zstd
w.Sign(signer)                                // optional, before the header
w.WriteHeader(header)
w.WriteEvents(events)                         // whole streams, commit order
w.WriteBlob(meta, reader)                     // reader must deliver exactly meta.Size bytes
w.Close()                                     // writes the trailer (and signature)

bundle.Codec{}.NewReader(in, outbound.DefaultBundleLimits()).Read(handler) // Header, Events, Blob, Trailer callbacks
```

The writer refuses what a reader would refuse (a stream that does not start at version 1, a gap, a blob of the wrong
length), so a bundle that was written can be read back.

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
  by whole days (24 hours each, in UTC, rounded down so the newest entry never lands after the target). A shift by
  whole days adds the same amount to every time, so the order of entries and the time between them are kept exactly;
  there is no time zone involved. Local clock times can differ by an hour after a daylight saving change. A shift that
  worked on the wall clock of a zone reversed entries in the hour that a change repeats or skips, which is why it is not
  used. Envelope times and times in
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

A verbatim import keeps the storage keys of the bundle, so it only accepts the key `AttachFile` derives:
`incidents/<incidentID>/<attachmentID>` of the imported incident and the attachment. An `AttachmentAdded` event
with another key, or a blob whose key no `AttachmentAdded` event of the bundle names, fails the import with
`IMPORT_INVALID`. Otherwise a bundle could replace, delete or (through the attachment) read a file of another
incident on this server. A copy rebuilds every key and needs no such check.

### Waiting for the read models

When everything is written, the job enters its own state `PROJECTING` and waits until the projector has applied what
it wrote (`outbound.ProjectionProgress`, answered from the projection checkpoints, so it is also right when another pod
runs the projector). Only then is the import `DONE`. The projector works in order and the importer's ownership is the
last thing written, so the incident appears in the list with all of its content. If the projector does not catch up
within five minutes the import still ends as done, with a note. The UI fetches the incident list again when an import
turns done; before, the list view kept the copy it had fetched before the incident existed.

### Provenance

Imported events carry `metadata.origin = {kind: "import", bundle, sourceInstance, mode, shiftSeconds, at}`.

## Interfaces

| What | How |
| --- | --- |
| Export | `GET /api/v2/incidents/:id/export?attachments=true` (or `false`; session cookie). Streams `application/vnd.sitrep.bundle` |
| Upload | `PUT /api/v2/incidents/import/:id?offset=N`, body is the next chunk, header `X-Sitrep-Upload: 1`. Answers `{"size": n}`; `409` with the current size if the chunk does not continue the file; `413` beyond `import.max-size` |
| GraphQL | `beginIncidentImport`, `previewIncidentImport(id)`, `confirmIncidentImport(id, input)`, `discardIncidentImport(id)`, query `incidentImportStatus(id)`, and `Incident.canExport` |
| Keys | `GET /.well-known/jwks.json` (no login) |

Import states (`ImportState`): `UPLOADING` and `UPLOADED` (the file is arriving or complete), `READY` (previewed), `IMPORTING`
(events are written), `PROJECTING` (written, waiting for the read models), `DONE`, `FAILED`, `INTERRUPTED` (the server stopped; confirm
again to continue).

Errors: `IMPORT_INVALID` (damaged, cut off, wrong hash or signature, over a limit), `IMPORT_UNSUPPORTED` (newer format or
event types), `IMPORT_EXISTS` (verbatim import of an incident that exists, or a divergent resume), `NOT_SUPPORTED` (for example
attachments are not enabled), plus `FORBIDDEN` and `NOT_FOUND`. Export answers 400, 403, 404 or 501 before the first byte.

## Configuration

| Setting | Environment | Helm | Default |
| --- | --- | --- | --- |
| `public-url` | `SITREP_PUBLIC_URL` | `publicUrl` (first ingress host if empty) | none; the host name is used |
| `signing-key-encryption-key` | `SITREP_SIGNING_KEY_ENCRYPTION_KEY` | `secrets.signingKeyEncryptionKey` | none; the key is stored in the clear |
| `key-discovery-allow-private` | `SITREP_KEY_DISCOVERY_ALLOW_PRIVATE` | `extraEnv` | off |
| `import.staging-dir` | `SITREP_IMPORT_STAGING_DIR` | `incidentImport.staging.persistence.*` (own volume, or `import` on the data volume) | a directory in the system temp dir |
| `import.max-size` | `SITREP_IMPORT_MAX_SIZE` | `incidentImport.maxSize` | `1gb` |

## Operating notes

- **Staging directory.** An upload and its manifest live in `import.staging-dir`. Uploads that were never imported are
  removed after 24 hours. Manifests of imports that failed or were interrupted are kept, because they are what lets an
  import be continued or discarded.
- **Several replicas share the directory.** The parts of one upload, and every later step, can reach any pod, so the
  directory must be a ReadWriteMany volume with close-to-open consistency (NFS, CephFS and the cloud file services have it).
  In Helm: `incidentImport.staging.persistence.enabled=true` with a ReadWriteMany `storageClass` (or an `existingClaim`).
  With one replica and the main `persistence` enabled, the chart uses the directory `import` on that volume; without any
  volume it is the pod's `/tmp`, which a replaced pod loses. With several replicas and no shared volume the chart does
  not refuse to render (that would break the upgrade of installations that do not import), but `NOTES.txt` warns.
- **A running import says it is alive.** The job refreshes the time in its manifest every 10 seconds, and every pod sweeps
  the staging directory once a minute. An import that no pod runs and that has been quiet for 90 seconds is marked
  `INTERRUPTED` and can be continued; one that another pod is running is left alone.
- **Unfinished imports.** A failed or interrupted import leaves an invisible, partly imported incident in the event store
  (see [Hidden import](#hidden-import)). It is resumed by confirming again.
  Removing it is automated: `ensureHiddenAccess` records `ImportStarted` on the incident's `IncidentTransfer` stream in
  the same transaction as the hidden access, and `DiscardImport` records `ImportDiscarded`. The retention run (the
  projector's hourly cycle) archives the streams of every import that has no `ImportedFrom` and was discarded, or was
  started more than `import.unfinished-max-age` ago (default 168h, `0` turns the age off), the same way it archives a
  deleted incident, and the read models are rebuilt. So a discarded import disappears within about an hour, and until
  then it stays invisible.
- The example ingress allows 30 MB request bodies. The UI sends 8 MiB chunks, so the limit only matters for the
  chunk size.
- Bundles name the server that wrote them by the domain of `public-url` (environment `SITREP_PUBLIC_URL`, Helm
  `publicUrl`, which defaults to the first ingress host). Without it the host name is used, which the importing server
  cannot make sense of. The same address will identify the server in connections between servers.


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

## Tests

- Bundle codec: `internal/adapter/outbound/transfer/bundle` (round trips, tampering, limits, a fuzz target).
- Transforms: `internal/core/domain/eventcatalog/transform` (every registered event type is covered).
- Store behaviour on all backends: `internal/adapter/outbound/conformance` (`EventTransfer`).
- Services: `internal/core/service/transfer_test.go`, `import_test.go` (verbatim, copy, shift, interrupted
  import, tampered bundle, disallowed attachment).
- Whole stacks: `internal/cli/transfer_stack_test.go` (SQLite to SQLite) and, with `-tags integration`,
  PostgreSQL to SQLite and SQLite to PostgreSQL.
