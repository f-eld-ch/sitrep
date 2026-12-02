# Incident export and import

Status: **in progress** (branch `feat/incident-export-import`). Built first; federation builds on it, see
[federation.md](federation.md).

## Implementation status

| # | Step | Status |
|---|------|--------|
| 0 | Write both plans into `plans/` | [x] |
| 1 | Foundations: registry accessor, `CanonicalHash`, `eventcatalog`, schema snapshot, golden events | [x] |
| 2 | Store ports: `ReadIncident`, `AppendReplicated`, `MessageCounter.Seed` on all backends | [x] |
| 3 | Protobuf tooling, `sitrep.transfer.v1`, bundle writer and reader | [x] |
| 4 | Transforms: `Rekey` and `Retime` | [x] |
| 5 | Access and audit: `incident.export`, `IncidentTransfer`, `InitializeHidden` | [x] |
| 6 | Export: service, REST endpoint, wiring | [x] |
| 7 | Import: staging, upload, preview, confirm job, hidden import, GraphQL | [x] |
| 8a | Flipt flag `incident-export-import` (separate small change, merged first) | [x] |
| 8b | UI: API module, import page, export action, tests | [x] |
| 9 | Developer docs (admin and user docs go to `../sitrep.ch`, separate pull request) | [x] |
| 10 | Update `federation.md` and these tables after the implementation | [x] |

## Open questions

- Actor name directory in bundles (deferred; see federation plan, "Actor display names").
- Signing exports with the key (the key exists, the signature in the bundle header and the verification on import
  do not). Verifying a bundle from a reachable server would fetch `/.well-known/jwks.json` of the domain in the header,
  which needs the same address rules as admin-entered federation URLs (https only, no private ranges, short timeout).
- Whether `import.time-zone` is needed or `time.Local` is enough for whole-day shifts.
- How verbatim import detects an incident that exists only as an archived read-model row (needs a small
  query or port; verify during step 7).
- Exporting an archived incident: an archived incident has no events, so export currently answers "not found" instead of the planned `INCIDENT_ARCHIVED`. Distinguishing the two needs the archive check from step 7.
- The instance name in bundles is the domain of the configured `public-url` (host name if unset). Federation still needs a
  stored, stable instance identity (keys), which belongs to `FederationIdentity`.

## Current task: build incident export and import

The work is done on a branch, in the steps below. Nothing is committed unless the user asks. The gates
from AGENTS.md run after each step: `golangci-lint fmt ./...`, `golangci-lint run ./...`, `go test ./...`,
and `go test -tags integration ./...` for steps that touch store adapters, projections or migrations. UI
steps run `yarn fmt && yarn lint && yarn typecheck && yarn test --run`, plus `yarn codegen && yarn
codegen:check` when GraphQL documents change.

### Task 0: write the plans into the repo (first)

- `plans/federation.md`: the federation design (now in that file), refined with
  what this export/import plan changes: transfer messages shared with the bundle, the reserved metadata key
  `origin`, the `IncidentTransfer` aggregate (instead of `Publication`), `incident.export` as the action,
  `MessageCounter.Seed`, `eventcatalog`, and the corrected derived-ID facts. It ends with "Open
  questions" and a status table (all unchecked) so it can be resumed.
- `plans/incident-export-import.md`: this plan with a status table, for resuming.
- Both link to each other. No change to `docs/`. No index file.

### Findings that shape the design (verified in the code)

- **No registry accessor.** `eventsourcing.Root.registry` is private and per aggregate instance. A new
  accessor and an `eventcatalog` package are needed to list every (stream type, event type) pair.
- **Event names repeat across aggregates** (`Imported`, `Renamed`, ...), so the key is (stream type, event
  type).
- **No per-event fixtures or enumerating tests exist.** Golden events are new.
- **`Append` writes `aggregate_index` only at version 1; recorded_at is the column default (PG), the clock
  (SQLite) or `time.Now` (inmem).** inmem has no index at all.
- **`Append` doesn't notify.** The services call `notifier.Notify` after commit.
- **`MessageCounter` has only `Next`.** `next_number` holds the last number given out. Seeding needs a new
  `Seed` method on the port and its three implementations.
- **The domain rejects a restricted incident without an owner** (`Initialize`). Hidden imports need a new
  domain method.
- **In open-operational mode every action except delete is allowed for everyone** (three checkers, four
  SQL statements, inmem `actionsForMode`). `incident.export` must be special-cased like delete.
- **Derived IDs don't break lookups.** The message-map division and layer are found by `Kind`, not by
  derivation. `feature.DeriveID`'s client key isn't stored. So a generic remap is safe. Re-deriving
  `MessageMapDivisionID` for the new incident is only done to keep the invariant of incidents opened by
  `Open` (it's a cheap special case).
- **No `Transition` checks time or cross-stream IDs.** Command-side checks do: a message time more than
  5 minutes in the future is refused, time is locked after triage, feature changes must follow the placed
  time, and non-message feature times must not be in the future.
- **Times that carry meaning also live in the envelope** (`OccurredAt`): message created/triaged times,
  feature fallback and placed times, the resource alert time, incident created/deleted times, and
  `readmodel.incident.updated_at` that auto-close uses.
- **Attachment keys embed both IDs** (`incidents/<incidentID>/<attachmentID>`), the blob store parses them,
  and `AttachmentAdded` has `Size` and `Checksum` (`sha256:<hex>`).
- **The UI has no modal or wizard, no upload progress, no `Europe/Zurich` configuration** (browser time
  zone, dayjs without the timezone plugin), a layering rule (only `src/api/` imports Apollo), and a
  Flipt flag convention for larger features.
- **Retention:** archived incidents have no events left, the read-model row stays with `is_deleted=true`.
  `archived_incidents` is only written by the retention adapters.
- **CORS** allows only GET, POST and OPTIONS and the headers `Content-Type`, `Authorization` and
  `X-Sitrep-Upload`. A chunked `PUT` needs `PUT` and the extra header added.
- **Ingress limit.** Example values set `proxy-body-size: 30m`.

### Design decisions

1. **Reserved metadata key `origin`** (excluded from the canonical hash) records provenance of imported
   events: `{kind: "import", bundle, sourceInstance, mode, shiftedBy, at}`. Federation reuses it later with
   `kind: "federation"`.
2. **Canonical hash:** `eventsourcing.CanonicalHash(e)` computes SHA-256 over RFC 8785 canonical JSON
   (`jsontext.Value.Canonicalize`) of `{stream_type, stream_id, version, event_type, data, metadata
   without "origin"}`. Timestamps are not hashed. A per-stream chain `prev_sha256` is kept in bundles.
3. **`eventcatalog` package** (`internal/core/domain/eventcatalog`): imports the seven domain packages and
   exposes `Aggregates() map[streamType]func(uuid.UUID) eventsourcing.Aggregate` and
   `EventTypes() map[key]reflect.Type` (through a new `eventsourcing.RegisteredTypes(a)` accessor). The
   import service, the schema snapshot, the golden events and the transform tests all use it. Allowlisted
   stream types for transfer: `Incident, Message, Layer, Feature, Schadenplatz, Resource`.
4. **Store ports.** `EventStore.ReadIncident(ctx, incidentID, after Cursor, limit) ([]Event, Cursor, error)`
   joins `aggregate_index` (same cursor and watermark as `Read` on PG; `seq > ?` on SQLite; an owner map on
   inmem). `EventStore.AppendReplicated(ctx, incidentID, []Event) (Cursor, error)` inserts rows verbatim
   with explicit `recorded_at`, upserts `aggregate_index`, and maps a unique violation to `ErrConflict`.
   Idempotency (skip identical, refuse divergent) lives in the service, which compares hashes against what
   `Load` returns. The caller notifies after commit.
5. **Bundle** (`internal/adapter/outbound/transfer/bundle`): protobuf messages in package
   `sitrep.transfer.v1` (`BundleHeader`, `EventBatch`, `Event`, `BlobChunk`, `BundleTrailer`),
   length-delimited, optional zstd (`klauspost/compress`, promoted from indirect to direct). Header holds
   format version, SitRep version, source instance ID, incident ID and the event types used, plus reserved
   `signature` and `encryption` fields. The trailer holds counts and the head hash of each stream. Bundles
   are **unsigned** in this release (integrity by hash chain and trailer only; the preview says
   "unsigned"). Messages are shared with the later federation API, which imports this proto package.
   Protobuf tooling: `buf` pinned as a `go tool` in go.mod (as gqlgen is), `buf.yaml`, `buf.gen.yaml`, a
   `go:generate` line, generated code committed, and a CI check like the GraphQL one.
6. **Transforms** (`internal/core/domain/eventcatalog/transform`): `Rekey` and `Retime` walk decoded typed
   events by reflection. Decoding uses `RejectUnknownMembers`, so a bundle from a newer version is refused
   instead of silently losing fields in COPY mode.
   - `Rekey`: new incident ID from `ids.New()`; every other typed ID `uuid.NewSHA1(newIncidentID, oldID)`
     (deterministic, so a retry gives the same IDs); `MessageMapDivisionID(old)` becomes
     `MessageMapDivisionID(new)`; `StorageKey` is rebuilt as `incidents/<new>/<newAttachment>`.
     `Incident.ParentLinked.ParentID` is kept in VERBATIM and, in COPY, followed by an appended
     `ParentUnlinked` event (a normal command at finalize) unless the admin picks a new parent.
   - `Retime`: shifts every `time.Time` and `*time.Time` field and the envelope `OccurredAt` and
     `RecordedAt` by a delta fixed at confirm. Anchors: newest entry = now (default), or a chosen start
     time. Option "whole days in the server time zone" keeps the clock time across daylight saving (the
     server zone is `time.Local` unless an `import.time-zone` option is set). Free-form text and GeoJSON
     properties are not shifted. `kpi.Summary` holds durations only and is unchanged.
7. **Access.** New action `incident.export`: granted to owner and manager in all three role tables, special
   cased like delete in the three checkers, the four postgres/sqlite SQL statements and inmem
   `actionsForMode`; `Version()` 5 to 6 in the three access handlers; tests extended. GraphQL
   `Incident.canExport` with `canExport: resolver: true` in `gqlgen.yml`. Import, preview and confirm
   need `system_admin.manage` (`GlobalAccessChecker`).
8. **Audit aggregate `IncidentTransfer`:** one stream per incident, `Owned`, ID `uuid.NewSHA1(incidentID,
   "transfer")`, events `Exported{by, withAttachments}` and `ImportedFrom{sourceInstance, bundle, mode,
   shiftedBy, by}`. It is not in the transfer allowlist. Federation later adds `Published`, `Paused`,
   `Resumed` and `Withdrawn` to it.
9. **Hidden import.** New domain method `IncidentAccess.InitializeHidden(at, actor)` (restricted, no
   owner, no grants). The import service first creates the hidden access stream, then appends the events in
   batches (500 events or 1 MB per transaction), then finalizes: owner = importer, default template grants,
   optional link to a chosen parent (`LinkIncidentParent` rules), `MessageCounter.Seed(max number)`, notify.
   A failure leaves an invisible partial incident that a retry completes by comparing watermarks, or that
   an admin discards.
10. **Staging and jobs (decided: background job with polling).** `import.staging-dir` (default `<os temp>/sitrep-import`) and `import.max-size`
    (default 1gb) options. Upload goes to a temp file plus a JSON manifest in the staging directory. The
    preview reads the whole file once. Confirm starts a background job (goroutine) that updates progress in
    the manifest; the UI polls `incidentImportStatus(id)`. A restart marks unfinished jobs "interrupted";
    confirming again resumes. The docs say a shared volume or sticky routing is needed with several
    replicas. A sweeper removes staged files after 24 hours.
11. **Attachments.** Export lists attachments from the events (added minus removed) and streams blobs from
    the blob store as `BlobChunk` messages (256 KiB). Import verifies SHA-256 and size against the
    `AttachmentAdded` checksum, applies the same content-type allowlist and 25 MiB cap as uploads, and
    writes with `blobs.Put` under the (rekeyed) key. Missing blobs on export are counted and reported.
12. **Out of scope now:** actor name directory in bundles, signatures, sealed (HPKE) bundles, exporting
    archived incidents (clear `INCIDENT_ARCHIVED` error), CLI commands.

### Steps (stacked, each ends with the gates)

1. **Foundations.** `eventsourcing.RegisteredTypes` and `CanonicalHash`; `eventcatalog` package; event
   schema snapshot (`testdata/event-schema.json`, field names, JSON names, kinds, optionality, integer
   range check); golden events per (stream, event) generated by a deterministic reflection filler and
   committed; table tests for the hash (key order, whitespace, number forms, excluded `origin`, single
   field change, chain). No behavior change.
2. **Store ports.** `ReadIncident`, `AppendReplicated`, `MessageCounter.Seed` with the Postgres, SQLite and
   inmem implementations (inmem gets an owner map filled in `Append`), conformance tests in `RunEventStore`
   (owned fixture aggregate, order across streams, replay, `recorded_at` kept, index upsert, counter
   seeding), plus the integration test that round-trips random JSON through `jsonb` and SQLite and compares
   canonical hashes.
3. **Protobuf and bundle.** Buf tooling, `sitrep.transfer.v1`, bundle writer and reader with hash chain,
   trailer and zstd, size limits, `FuzzBundleReader` with a few hand-written bad files.
4. **Transforms.** `Rekey` and `Retime` with property tests: coverage over every registered event type
   (no old ID or old time survives), order and intervals preserved, derived division ID, storage key,
   unknown member refused.
5. **Access and audit.** `incident.export` end to end (domain, checkers, SQL, handlers, tests,
   `canExport`), the `IncidentTransfer` aggregate and its registration, `InitializeHidden`.
6. **Export.** `TransferService.ExportIncident` (access check, archived check, stream the bundle, audit
   event), inbound port, Factory builder, wiring in the three stacks and the three test stacks, REST
   `GET /api/v2/incidents/:id/export?attachments=` with direct streaming (not `ServeContent`), `Stack`
   field and `serve.go`, error mapping, tests (httptest plus service round trip).
7. **Import.** Staging and manifest, chunked upload endpoint (CORS `PUT` and headers, `X-Sitrep-Upload`,
   size limit), `incidentImportPreview`, `confirmIncidentImport`, `incidentImportStatus`,
   `discardIncidentImport` in GraphQL, the job, hidden import, finalize, blob validation, sweeper, new
   sentinels and presenter codes (`INCIDENT_ARCHIVED`, `IMPORT_INVALID`, `IMPORT_UNSUPPORTED`,
   `IMPORT_EXISTS`), config options, helm values, tests: verbatim and copy round trips on inmem and SQLite,
   shifted copy keeps working (add messages and features), interrupted import is invisible and resumes,
   unknown event type refused, wrong checksum or content type refused, PG to SQLite and SQLite to PG under
   the integration tag.
8. **UI.** `src/api/transfer` (documents, mapper, commands with XHR upload and progress, polling hook,
   errors and four-language i18n), the import page (upload, preview, mode and shift options, confirm,
   progress, result) at `/incident/import`, an "Import" button in the list toolbar, an "Export" section on
   the incident edit page gated by `canExport` with a plain download link, vite dev proxy entries, a
   `canExport` field in `GET_INCIDENT_DETAILS`, container and hook tests, `yarn codegen`. All entry points
   read `useBooleanFlagValue("incident-export-import", false)` (decided).
   - **Flag first (policy):** before step 8 starts, `ui/features.yaml` gets the flag `incident-export-import`
     with the segments `Development` and `earlyadopter`, the tracking comment (owner, removal within 3
     months after release), validated by `flipt validate`. It is a separate small change that must be
     merged before the UI work that depends on it, as `docs/development/FeatureFlag.md` requires. The
     backend has no flag.
9. **Docs.** A developer note in `docs/development/` (`Backend Architecture.md` section plus a short
   export/import page). The administrator and user documentation in `../sitrep.ch/content/docs/` and the
   screenshot refresh are listed for a separate pull request; they are not done here.

### Last task: update the federation plan after the implementation

Revise `plans/federation.md` and the status table in both plan files: what was built, where it deviated
(ports, names, options), what the implementation showed about the federation assumptions (transfer proto
reuse, hash and `origin` handling, hidden import as the template for the inbox, store port behavior, job
and staging design), and the remaining steps with corrected sizes. Then stop for review.

### Verification (end to end)

- `go test ./...` and `go test -tags integration ./...` (conformance on all three backends, mixed-backend
  round trips); `go test -race ./...` before finishing.
- Manual: run two servers, export an incident with attachments from one, import it verbatim into the
  other and as a shifted copy into the same server; check the read models, the map layers, the message
  numbering, that a copy accepts new messages and features, that an interrupted import is invisible, and
  that the importer is owner.
- UI: `yarn` gates, plus a run in the browser of export download and the import wizard.

