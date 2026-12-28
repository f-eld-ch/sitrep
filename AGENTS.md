# SitRep Backend — Agent Guide

Read this before editing anything outside `ui/`.

The backend is a Go application using hexagonal architecture, event sourcing, and CQRS.
Design rationale, layer diagram, aggregate rules, and projector internals are all documented in
[docs/development/Backend Architecture.md](docs/development/Backend%20Architecture.md).
This file covers the practical concerns an agent needs to work safely in the codebase.

---

## Setup

Requirements: Go (version pinned in `go.mod`), Docker Compose, `golangci-lint`.

```bash
# 1. Start infrastructure (Postgres + Dex OIDC)
docker compose up -d

# 2. Run migrations (goose, embedded in the binary)
go run . migrate up

# 3. Start the server
go run .
```

The server listens on `:4180` by default (configurable via `config.yaml` — gitignored, never commit).
Local auth uses a static actor — no OIDC round-trip required for development.

---

## Documentation

This repository holds **developer documentation only**, in [docs/development](docs/development).
Documentation for administrators (installation, configuration, Helm, access control, verifying releases)
and users lives in the website repository [f-eld-ch/sitrep.ch](https://github.com/f-eld-ch/sitrep.ch),
checked out next to this one as `../sitrep.ch` and published at <https://sitrep.ch/docs/>.

- Do not add administrator or user documentation here. [docs/administrator](docs/administrator) only holds
  a README that links to the website.
- When a change affects what an administrator or user sees (a config option, a CLI command, a Helm value,
  a UI flow, a release artefact), update the pages in `../sitrep.ch/content/docs/` as part of the same
  piece of work (separate repository, separate pull request). See that repository's `AGENTS.md` for its
  language, terminology and layout rules.
- Link to website pages by their public URL, not a relative path.

---

## Before every commit — mandatory gates

Run these in order. `fmt` rewrites files; `run` checks what `fmt` produced.

```bash
golangci-lint fmt ./...
golangci-lint run ./...
go test ./...
```

| Command                  | What it checks                                    |
| ------------------------ | ------------------------------------------------- |
| `golangci-lint fmt ./...` | Canonical Go formatting (replaces `gofmt`)       |
| `golangci-lint run ./...` | Static analysis, import discipline, style rules  |
| `go test ./...`           | All unit tests (PostgreSQL tests need `-tags integration`, see Testing) |

CI runs identical checks and rejects anything that fails.
Do **not** use `gofmt` directly — `golangci-lint fmt` is the single formatter.

### Commit messages

Conventional Commits, scoped by area:

```
feat(incident): add ChangeLocation command
fix(projection): make Moved/Restyled idempotent on replay
chore(migrations): add 00006_drop_readmodel_fks
refactor(service): extract division validation into aggregate
```

Common scopes: `incident`, `message`, `layer`, `feature`, `projection`, `migrations`, `graphql`,
`auth`, `cli`.

---

## Testing

All tests use [`testify`](https://github.com/stretchr/testify) — `assert` for non-fatal checks,
`require` for fatal ones (stops the test immediately on failure).

```go
import (
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

require.NoError(t, err)
assert.Equal(t, "expected", actual)
```

Never use `t.Fatal` / `t.Error` directly. Never use `log.Fatal` in tests.

### Running tests

```bash
go test ./...                                 # all packages
go test ./internal/core/service/...           # one subtree
go test -run TestRecordMessage ./...          # single test by name
go test -race ./...                           # race detector (run before PRs)
```

### Test strategy

Unit tests do **not** require Postgres. The in-memory stack
(`internal/adapter/outbound/eventstore/inmem`) is wired for all unit and integration tests.
Use `internal/cli/stack.go`'s `inmem` builder as the reference for how to assemble a full stack
in tests.

Three tiers:

- **Domain tests** — construct the aggregate directly, call commands, assert on the pending event
  list or accessor values. No services, no repositories.
- **Service tests** — use the in-memory event store and in-memory projector. Call `proj.CatchUp(ctx)`
  between a write and a read-model assertion to flush the projection synchronously.
- **Resolver tests** — exercise the full GraphQL resolver layer with the in-memory stack wired in.
  Use `internal/adapter/inbound/graphql/resolver_test.go` as the pattern.

### Integration tests (PostgreSQL)

Postgres-only behaviour (optimistic concurrency, advisory locks, `NOTIFY`/`LISTEN`, the SQL of the
Postgres adapters) is tested against a real PostgreSQL in a container, started with
[testcontainers](https://golang.testcontainers.org/modules/postgres/). These tests are opt-in:
they carry the `integration` build tag, so `go test ./...` neither compiles nor runs them and needs no
Docker.

```bash
go test -tags integration ./...                                   # everything, including PostgreSQL
go test -tags integration ./internal/adapter/outbound/conformance/ # the shared suite on PostgreSQL
```

CI runs `-tags integration`, and `.golangci.yaml` sets `run.build-tags` so the tagged files are linted.
The tests fail, not skip, when no container runtime is available: asking for the tag means asking for
these tests to run.

How to write them:

- File names end in `_integration_test.go` (or the whole file starts with `//go:build integration`).
- The package has a `TestMain` that calls `os.Exit(pgtest.Main(m))`. `internal/testutil/pgtest` starts
  one container per package, migrates it once and takes a snapshot.
- Each test calls `pgtest.Pool(t)` and gets a pool on a database that is restored to the snapshot
  afterwards, so tests are isolated. Do **not** use `t.Parallel()` in these tests (they share the
  container); use goroutines inside a test for concurrency.
- To test a Postgres adapter against the shared behaviour, add the case to the conformance suite
  (`internal/adapter/outbound/conformance`), which runs on the in-memory, SQLite and Postgres backends.
  Use a separate integration test only for behaviour the other backends do not have.

Run them before pushing a change to a Postgres adapter, a projection handler or a Postgres migration.

Requirements: Docker or Podman. The tests start `cgr.dev/chainguard/postgres:latest` (the image `docker-compose.yml` uses); set `PGTEST_IMAGE` to test another image or pull from a mirror, for example `PGTEST_IMAGE=postgres:18-alpine`. CI uses the default image. With rootless Podman, point testcontainers at its socket:
`export DOCKER_HOST=unix://$XDG_RUNTIME_DIR/podman/podman.sock`. If the reaper container (Ryuk) fails to
start, set `TESTCONTAINERS_RYUK_DISABLED=true`.

---

## Directory layout

```
/
├── api/schema.graphql          — shared SDL contract; gqlgen and codegen read from here
├── migrations/                 — goose migration files (SQL + Go)
│   ├── *.sql                   — named NNNN_<slug>.sql
│   └── migrations.go           — registers Go migrations; set m.Source for display names
├── internal/
│   ├── eventsourcing/          — shared kernel: Root, TrackChange, Apply, Register, Owned interface
│   ├── core/
│   │   ├── domain/             — pure aggregates; zero infrastructure imports
│   │   │   ├── incident/
│   │   │   ├── message/
│   │   │   ├── layer/
│   │   │   ├── feature/
│   │   │   └── shared/         — error sentinels, value types (DivisionID, IncidentID, …)
│   │   ├── port/
│   │   │   ├── inbound/        — service interfaces called by resolvers
│   │   │   └── outbound/       — EventStore, Queries, Repositories, Transactor, …
│   │   └── service/            — application services + factory.go
│   ├── adapter/
│   │   ├── inbound/graphql/    — gqlgen resolver + generated code
│   │   └── outbound/
│   │       ├── eventstore/
│   │       │   ├── postgres/   — Postgres event store + projector + projection handlers
│   │       │   └── inmem/      — in-memory event store + synchronous projector (tests)
│   │       ├── queries/
│   │       │   ├── postgres/   — SQL read-model queries
│   │       │   └── inmem/      — in-memory read-model queries (tests)
│   │       └── user/postgres/  — user repository
│   ├── cli/
│   │   ├── serve.go            — composition root: wires every concrete type
│   │   └── stack.go            — postgres / inmem stack builders (shared by main + tests)
│   └── platform/identity/      — ActorFrom(ctx), LocalEnforcer
└── server/                     — Echo HTTP server, OIDC middleware, routes
```

---

## Key invariants

These are easy to get wrong and not always caught by the compiler.

### Nothing in `internal/core/` may import infrastructure

`internal/core/domain/` and `internal/core/service/` must not import `pgx`, `echo`, `gqlgen`,
or any other infrastructure package. The compiler won't stop you — the depguard linter will.
Run `golangci-lint run` before assuming an import is allowed.

### Compile-time interface assertions

Every adapter file that implements a port interface carries a blank-identifier assertion:

```go
var _ outbound.EventStore = (*EventStore)(nil)
```

Add one whenever you implement a new interface. It surfaces missing methods at build time, not
at runtime.

### Handlers must be idempotent

Projection handlers are replayed from the beginning whenever `Version()` changes, and from the
last batch cursor on restart. Every `Apply` case must produce the same result regardless of how
many times it runs. Use `INSERT … ON CONFLICT DO UPDATE` or remove-then-add patterns — never
plain `INSERT`.

### Mutation resolvers never call `outbound.Queries`

After a write, the resolver returns data from the aggregate state DTO (`inbound.IncidentState`,
`inbound.MessageState`, …) — not from the read model. The projector is asynchronous; a `Queries`
call in the same request would race.

### `TrackChange` calls `Transition` immediately

In-memory state is updated before the event is saved. A command that calls `TrackChange` twice
will see the updated state from the first call when it executes the second. This is intentional —
do not re-read from the aggregate between `TrackChange` calls.

### Cross-stream invariants need explicit guards

Optimistic concurrency only protects the stream being saved. If a service validates an invariant
across multiple aggregate streams, serialize that validation/write window behind an outbound port.
Incident hierarchy writes use `outbound.IncidentHierarchyGuard.LockForUpdate` for this reason:
parent links are stored on child streams, while the two-level/no-cycle invariant depends on several
incident streams. Do not import Postgres advisory locking into `internal/core/`; keep locking in the
adapter implementation.

### Service signatures

Application service methods always accept a `context.Context` first and return an error last.
Side-effecting methods return a state DTO as the first return value.

### Command signature convention

```go
func (a *Aggregate) CommandName(domainArgs ..., actor string, at time.Time) error
```

Actor string and timestamp always come last, in that order. The aggregate never reads the clock.

---

## Logging

The application uses the standard library `log/slog` throughout. The default logger is configured
at startup by `internal/cli/log.go` and replaced with the OTel fan-out logger when
`OTEL_EXPORTER_OTLP_ENDPOINT` is set (`internal/cli/otel.go`). You never initialise a logger
yourself — use the package-level functions.

### Always use typed `slog.Attr` constructors

Never pass loose alternating key/value pairs. The console handler stringifies values
automatically; the OTel log bridge does not, so untyped values lose their type — or are dropped —
once logs are exported. `sloglint`'s `attr-only` rule enforces this.

```go
// correct — typed attributes
slog.DebugContext(ctx, "creating layer",
    slog.String("incident_id", incidentID.String()),
    slog.String("actor", actor.Sub))
slog.InfoContext(ctx, "migration applied", slog.Int64("version", r.Source.Version))
slog.ErrorContext(ctx, "service error",
    slog.String("operation", op), slog.String("error", err.Error()))

// wrong — loose key/value pairs
slog.DebugContext(ctx, "creating layer", "incident_id", incidentID, "actor", actor.Sub)
```

Mapping rules:

| Value                                             | Attribute                                  |
| ------------------------------------------------- | ------------------------------------------ |
| `uuid.UUID`, domain IDs, anything with `String()` | `slog.String(k, v.String())`               |
| `error`                                           | `slog.String("error", err.Error())`        |
| named string types (`shared.TriageStatus`, …)     | `slog.String(k, string(v))`                |
| `int` / `int64` / `uint`                          | `slog.Int` / `slog.Int64` / `slog.Uint64`  |
| `bool`, `float64`                                 | `slog.Bool`, `slog.Float64`                |
| `time.Time`, `time.Duration`                      | `slog.Time`, `slog.Duration`               |
| slices                                            | render to a string (e.g. `strings.Join`)   |

Keys are `snake_case`; the error key is always `error`. `slog.Any` is a last resort — prefer
rendering the value explicitly.

When attributes are assembled conditionally into a `[]slog.Attr`, log via `slog.LogAttrs`
(a `[]slog.Attr` cannot be spread into the `...any` parameter of `InfoContext` & co.):

```go
attrs := []slog.Attr{slog.String("operation", op)}
if fieldCtx != nil {
    attrs = append(attrs, slog.String("path", fieldCtx.Path().String()))
}

slog.LogAttrs(ctx, slog.LevelError, "resolver error", attrs...)
```

### Always pass context

Use the `Context` variants so that trace/span IDs are attached to every log line automatically:

```go
// correct — span IDs flow through
slog.DebugContext(ctx, "creating layer", slog.String("incident_id", incidentID.String()))

// wrong — never use the context-free variants inside request paths
slog.Debug("creating layer", ...)
slog.Info("migration applied", ...)
```

### Scoped loggers for long-lived components

Background components (projectors, servers) use a scoped logger stored on the struct so every
log line carries the component name without repeating it at every call site:

```go
type Projector struct {
    log *slog.Logger
    ...
}

func NewProjector(...) *Projector {
    return &Projector{
        log: slog.Default().WithGroup("projector"),
        ...
    }
}

// usage inside the struct — still passes ctx for trace correlation
p.log.InfoContext(ctx, "projection caught up",
    slog.String("handler", h.Name()), slog.Int("applied", n))
```

### Log levels

| Level   | When to use                                                             |
| ------- | ----------------------------------------------------------------------- |
| `Debug` | Per-operation entry points in services — args and actor sub             |
| `Info`  | Lifecycle events: server start, migration applied, projector ready      |
| `Warn`  | Degraded but recoverable: missing config, preflight warnings            |
| `Error` | Unexpected infrastructure failures only — see `logIfUnexpected` below   |

### Domain errors are not logged at the service layer

`internal/core/service/assertions.go` defines `logIfUnexpected`, which suppresses logging for all
expected domain sentinels (`ErrNotFound`, `ErrIncidentNotOpen`, `ErrAlreadyClosed`, …). Those
errors are normal business outcomes and are handled at the resolver boundary. Only call
`logIfUnexpected` (or log at `Error`) for infrastructure failures that indicate something is
genuinely broken. It takes `...slog.Attr` — pass typed attributes:

```go
logIfUnexpected(ctx, "UpdateIncident", err, slog.String("id", id.String()))
```

---

## OpenTelemetry instrumentation

All three signals (traces, metrics, logs) are exported via OTLP/HTTP when
`OTEL_EXPORTER_OTLP_ENDPOINT` is set. Without it, the SDK is skipped and the application runs
with no-op providers — no code changes needed for local development.

### Traces — service methods

Every application service method opens a span and defers its end. The tracer is obtained once at
construction time via `otel.Tracer`:

```go
type LayerService struct {
    tracer trace.Tracer
    ...
}

func NewLayerService(...) *LayerService {
    return &LayerService{tracer: otel.Tracer("github.com/f-eld-ch/sitrep/service"), ...}
}

func (s *LayerService) CreateLayer(ctx context.Context, ...) (shared.LayerID, error) {
    ctx, span := s.tracer.Start(ctx, "LayerService.CreateLayer",
        trace.WithAttributes(
            attribute.String("incident.id", incidentID.String()),
            attribute.String("layer.name", name),
        ))
    defer span.End()

    // ... do work ...

    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return shared.LayerID{}, err
    }
    // Set output attributes after success
    span.SetAttributes(attribute.String("layer.id", layerID.String()))
    return layerID, nil
}
```

Rules:
- Pass `ctx` from `tracer.Start` into all downstream calls — this propagates the span context.
- Set **input** attributes at span start, **output** attributes (e.g. generated IDs) on success.
- Call `span.RecordError` + `span.SetStatus(codes.Error, …)` on every error return.
- Use the tracer name `"github.com/f-eld-ch/sitrep/service"` for all application services.

Automatic instrumentation (no changes needed):
- HTTP layer: `otelecho` middleware
- GraphQL: `otelgqlgen` middleware
- SQL: `otelpgx` tracer on the pool

When you add a new service method, follow the pattern above. When you add a new adapter that
performs I/O (HTTP call, SQL query), check whether an OTel contrib library already instruments it
before adding manual spans.

### Traces — projector

All projector implementations use `otel.Tracer("sitrep/projector")`. Keep spans around finite
units of work: lock-acquire attempts, checkpoint initialization, catch-up, handler reset/rebuild,
retention, and per-event apply. Do not wrap long-lived `Run` loops or leadership periods in spans;
the `projector.running` gauge covers lifecycle. Attach stable attributes such as handler name,
lock name, stream type, event type, stream ID, event version, and applied-event counts. Record
errors and set span status before returning them, but treat `context.Canceled` during shutdown as
a normal lifecycle outcome rather than a span error.

The Postgres projector relies on `NOTIFY` rather than periodic polling. Its notifier keeps a
persistent `LISTEN` connection while the projector is running so notifications can queue while a
catch-up pass is applying events.

### Metrics — projector

The projectors expose counters, histograms, and gauges registered via `otel.Meter`:

| Metric name                  | Type      | Attributes                        |
| ---------------------------- | --------- | --------------------------------- |
| `projector.events.applied`   | counter   | `handler`                         |
| `projector.catchup.duration` | histogram | —                                 |
| `projector.errors`           | counter   | `handler`, `type` (checkpoint/read/apply) |
| `projector.dead_letters`     | counter   | `handler`                         |
| `projector.leadership.acquired` | counter | —                                 |
| `projector.lock.contended`   | counter   | —                                 |
| `projector.running`          | gauge     | `backend`                         |

When adding metrics elsewhere, obtain a meter with a package-scoped name:

```go
meter := otel.Meter("sitrep/projector")   // or "sitrep/service", "sitrep/eventstore"
counter, _ := meter.Int64Counter("my.metric",
    metric.WithDescription("What it counts"),
    metric.WithUnit("{event}"),
)
```

Ignore the error from `meter.Int64Counter` — the OTel SDK returns a valid no-op instrument on
error; swallowing it is intentional and consistent with the rest of the codebase.

### Logs — OTel bridge

When OTel is configured, `internal/cli/otel.go` replaces the default `slog` handler with a
multi-handler that fans out to both stdout (text) and the OTLP log bridge (`otelslog`). The bridge
filters at `Info` and above — `Debug` lines go only to stdout. This is automatic; no code change
is needed to emit log records to the collector.

---

## Functional options

The codebase uses functional options for constructors where the number of dependencies would make
a plain function signature unwieldy, or where options are genuinely optional. Two variants are in
use — choose based on whether configuration can fail.

### Infallible options — `type Option func(*T)`

Used when setting a field cannot produce an error (e.g. `service.Factory`).

```go
// Type alias — just a function that mutates the struct.
type FactoryOption func(*Factory)

// Each option is a function that returns the option.
func WithTransactor(tx outbound.Transactor) FactoryOption {
    return func(f *Factory) { f.tx = tx }
}

func WithClock(clock outbound.Clock) FactoryOption {
    return func(f *Factory) { f.clock = clock }
}

// Constructor applies all options in order.
func NewFactory(opts ...FactoryOption) *Factory {
    f := &Factory{}
    for _, o := range opts {
        o(f)
    }
    return f
}

// Call site — at the composition root.
factory := service.NewFactory(
    service.WithTransactor(tx),
    service.WithClock(clock),
    service.WithIDs(ids),
    service.WithNotifier(notifier),
    service.WithMessageCounter(counter),
)
```

### Fallible options — `type Option func(*T) error`

Used when configuration can fail (e.g. `server.Server`, where wiring a route group may error).

```go
type Option func(*Server) error

func WithPort(port uint) Option {
    return func(s *Server) error {
        if port == 0 {
            return errors.New("port must be non-zero")
        }
        s.port = port
        return nil
    }
}

// Constructor collects errors rather than panicking.
func NewServer(opts ...Option) *Server {
    s := &Server{}
    for _, o := range opts {
        if err := o(s); err != nil {
            // surface at startup — a misconfigured server must not start silently
            panic(fmt.Sprintf("server option: %v", err))
        }
    }
    return s
}
```

### When to use functional options

Use them when a constructor has more than ~4 dependencies, or when some of those dependencies are
optional (e.g. OIDC client). For simple types with 1–3 required parameters, a plain constructor
is clearer — don't introduce options just for consistency.

The `service.Factory` pattern is the primary use case: it holds the **cross-cutting**
dependencies (transactor, clock, IDs, notifier) that every service needs, so they are injected
once rather than threaded through every `NewXxxService` call individually. Aggregate-specific
repositories are passed directly to the factory's service-builder methods, not via options,
because they are not shared across services.

---

## GraphQL — regenerating after schema changes

Edit `api/schema.graphql`, then regenerate:

```bash
go generate ./internal/adapter/inbound/graphql/...
```

This overwrites `schema.resolvers.go` — new resolver stubs are appended; existing implementations
are preserved. Never edit the generated `generated/` package by hand.

---

## Migrations

Migrations live in `migrations/`. Use goose conventions:

- SQL: `NNNN_<slug>.sql` with `-- +goose Up` / `-- +goose Down` annotations.
- Never change past migration files that may already be committed or applied; add a new migration instead. Only edit migration files that are still uncommitted and not yet applied anywhere.
- Go: register in `migrations/migrations.go` via `goose.NewGoMigration`; always set `m.Source`
  to the filename so the migration appears correctly in goose output:
  ```go
  m := goose.NewGoMigration(4, &goose.GoFunc{RunTx: up}, &goose.GoFunc{RunTx: down})
  m.Source = "00004_import.go"
  ```

### Postgres and SQLite parity

SQLite was introduced with commit `cc25fbb8` on 2026-09-13. Before that boundary, Postgres-only
historical migrations are expected: `00004_import.go` imports legacy Hasura data and
`00013_backfill_incident_access.go` repairs pre-RBAC Postgres data. SQLite was introduced after
RBAC and does not need either migration.

From the SQLite introduction onward, migrations must be created and maintained for Postgres and
SQLite in sync. This includes schema changes, read-model tables and columns, indexes, and data
backfills. SQL syntax may differ between dialects, and migration numbers may differ, but the
resulting schema and application-visible behavior must remain equivalent. A migration that adds
or repairs data in one backend requires a corresponding migration in the other backend; document
any deliberate exception here and in the migration source.

When adding a migration, update both `migrations/postgres/` and `migrations/sqlite/`, register Go
migrations in the matching `postgres.go` and `sqlite.go`, and test both migration sets with their
respective migration tests. Do not assume a squashed SQLite schema makes a later Postgres
migration unnecessary: existing SQLite databases still need an upgrade migration.

`00032_projection_rebuild_required.sql` (Postgres) and SQLite's `00020_projection_rebuild_required.sql` add the
`rebuild_required` flag. Both projectors store it before retention archives incidents and clear it in the
rebuild that finishes, so a rebuild that fails or a process that stops in between is repeated on the next
start. Only the Postgres projector also sets it when the event order check refuses a rebuild.

**Deliberate exception:** `00033_xid_epoch.sql` (Postgres only). The offset keeps event xids ordered across a
dump/restore of a Postgres cluster. SQLite has no cluster-wide transaction counter and orders events by its own
rowid, so it has no equivalent and needs no migration.

Migrations run automatically on `go run . migrate up`. Never apply schema changes by hand against
the dev database — they will be lost on the next `migrate up` run.

---

## Gotchas

- **`gofmt` is not the formatter.** Always use `golangci-lint fmt ./...`. Running `gofmt`
  directly may produce output that conflicts with the linter's expectations.

- **`service.Factory` is the wiring point.** When a service gains a new dependency, update
  `internal/core/service/factory.go` and both stack builders in `internal/cli/stack.go` (postgres
  and inmem). Tests that construct services directly will fail to compile otherwise.

- **Bump `Version()` when changing a handler's logic.** Forgetting this means the existing
  projection is not rebuilt after deploy — stale read-model data silently persists. Any change to
  a projection handler's `Apply` logic or its `Reset` schema must be accompanied by a
  `Version()` increment.

- **`Imported` events are fat by design.** Each aggregate has an `Imported` event that carries the
  full historical state. They are written once by the data migration and must not be used for normal
  domain operations. Do not add new `Imported` events for ordinary mutations.

- **Read-model FK constraints are dropped.** Migration `00006` drops the foreign-key constraints
  from `rm_incident_division`, `rm_message`, and `rm_layer_features` back to `rm_incident`.
  `TRUNCATE rm_incident` therefore does **not** cascade. If you add a new read-model table with an
  FK to `rm_incident`, drop that constraint in a new migration — otherwise projection rebuilds will
  fail.

- **Message numbers are counters, not sequence positions.** `eventsourcing.incident_counters` is
  locked for the duration of the write transaction to guarantee gapless assignment. Do not derive
  message numbers from list position or event version.

- **Feature IDs are derived server-side.** The UI sends a `clientKey` (the draw id) and the backend
  derives the ID with `feature.DeriveID(incidentID, clientKey)` (UUIDv5 scoped to the incident) and
  returns it. Re-sending the same key and payload is idempotent; the same key with a different
  payload fails with `CONFLICT`. Never accept a client-supplied feature ID on create.

- **Feature changes are ordered by effective time, not by when they were drawn.** Every feature
  event carries `EffectiveAt` (and the connected `MessageID`). Changes on the message map layer
  must reference a message and take effect at that message's time; the aggregate keeps the state
  that is latest by effective time. Events written before this existed have no `EffectiveAt` and
  fall back to their `OccurredAt`.
  On the free map, a time the user gives a feature (`FeatureChange.EffectiveAt`, set to
  `ChangeContext.SetsTime` by the service) is the feature's time: a move or restyle puts `placedAt`
  there, earlier or later, through the `Backdated` event (a historic name; the event type is
  persisted, do not rename it). The read models raise older change rows to it, so nothing is older
  than the feature. The future is refused. Removal and restore are only dated at the time given and
  do not re-date, and a feature drawn for a message keeps the message's time.
  A removed feature can be brought back with `Restored`, at or after its removal; the event carries
  the feature's state so the read models can place it again without a lookup.

- **The time of a message is fixed once it is triaged.** `Message.Correct` rejects a changed time
  with `ErrMessageTimeLocked` (`MESSAGE_TIME_LOCKED`) while the triage status is `DONE`: what is
  drawn for a message and acknowledged by a division takes effect at its time. Before that, the
  time may be corrected freely; sending the same time again is fine.

- **`Owned` interface for `aggregate_index`.** Aggregates that belong to an incident implement
  `eventsourcing.Owned` (`OwnerIncidentID() uuid.UUID`). The Postgres event store checks this
  interface in `Append` and upserts into `eventsourcing.aggregate_index` on version 1. New
  aggregates that are owned by an incident must implement this interface.
