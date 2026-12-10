# Keeping the event order valid after a database restore

Status: **proposal**, nothing implemented. Written after the 26.12.1 incident described below.

## What happened

The Postgres event store orders events by `(xid, seq)` and the projector only reads events whose `xid` is below
`pg_snapshot_xmin(pg_current_snapshot())` (`eventstore.go`, `Read` and `ReadIncident`). The `xid` is the id of the
Postgres transaction that wrote the event. It is stored as data in `eventsourcing.events.xid`, but the counter that
produced it belongs to the cluster, not to the data.

A dump and restore into a new cluster (here the upgrade from Postgres 18 to 19) copies the stored `xid` values and
starts the counter again at a low number. Events written before the restore had xids up to 78671, events written
after it started at about 851. For the projector, an event from a transaction "in the future" has not committed yet,
so 9631 of 9635 events were never read. Nobody noticed, because the read models were restored with the data. The
first projection rebuild (`readmodel.access` went from version 5 to 6 in 26.12.1) truncated the read model, found
nothing to replay and left 53 incidents without an `incident_access_mode` row. `IncidentAccessChecker.Can` denies
access without that row, so messages and resources of those incidents returned `NOT_FOUND`.

The same applies to every database on that cluster that was restored the same way, and to every handler: the next
`Version()` bump rebuilds it from an incomplete event stream.

## Goals and non-goals

Goals:

- A restore must not be able to silently hide events from the projector.
- A projection rebuild must never destroy a read model it cannot rebuild completely.
- After a restore the order of events stays correct without anyone editing them.

Non-goals:

- **The application never rewrites stored events on its own.** No automatic update of `xid` (or of anything else in
  `eventsourcing.events`). The one-off repair of an already broken database stays an explicit operator action.
- Dropping the xid watermark. It is correct inside a cluster, see "Alternatives".

## Proposal

Three parts, each its own pull request. They can ship in this order, and the first one alone would have prevented the
outage.

### 1. Detect and refuse (`fix(projection)`)

Two checks, both cheap with `events_xid_seq_idx`:

```sql
-- events no transaction of this cluster can have written
SELECT count(*), min(seq), max(seq) FROM eventsourcing.events
 WHERE xid >= pg_snapshot_xmax(pg_current_snapshot());
-- projector cursors that are ahead of the counter: new events would never be read
SELECT name FROM eventsourcing.projection_checkpoint
 WHERE cursor IS NOT NULL
   AND ('x' || encode(substring(cursor FROM 1 FOR 8), 'hex'))::bit(64)::bigint
       >= pg_snapshot_xmax(pg_current_snapshot())::text::bigint;
```

`pg_snapshot_xmax` is the next xid the cluster assigns, so an xid at or above it provably comes from another
cluster life. There is no time window and no guess, and a long transaction that holds `xmin` back does not trip it.
The second query matters as much as the first: a cursor restored from a dump that points at xid 78671 hides every
event written after the restore, which have lower xids.

What the application does:

- When the projector starts leading it runs both checks before its first catch-up and logs an error that names the
  counts, the boundary `seq` and the runbook. It does not stop the server and has no setting: the check is cheap,
  and the damage a broken order can do is stopped by the next point.
- Before any handler `Reset`, the projector runs the first check again. If it fails, the handler is not reset and
  keeps serving its current read model; the rebuild is parked with an error, so a release does not empty a read
  model it cannot refill.
- A gauge `eventstore.unreadable_events` and a counter for refused rebuilds (OTel, next to the projector metrics),
  so it shows up in monitoring.

### 2. A stored offset, so the counter cannot go backwards (`feat(eventstore)`)

Postgres owns the counter and a table cannot set it. The application can store an **offset** next to the data, so a
backup carries it:

- A one-row table `eventsourcing.xid_epoch (xid_offset bigint NOT NULL DEFAULT 0)`.
- Appends store the **effective xid**: `pg_current_xact_id()` plus `xid_offset`. `xid8` has no `+`, so the append
  statement computes `((pg_current_xact_id())::text::bigint + xid_offset)::text::xid8`.
- Reads compare against the effective watermark: `xid < (pg_snapshot_xmin(...)::text::bigint + xid_offset)::text::xid8`.
  Cursors hold effective xids, so they only ever grow, across restores too.
- When the startup check of part 1 finds that the highest stored xid is at or above `xmax + xid_offset`, the offset
  is raised to `max(xid) - xmax + margin` (the margin is large, `bigint` has room). That changes one number. It
  touches no event, no cursor and no read model, and later events sort after everything that is already stored.
  It runs under an advisory lock, in a transaction, before the server takes writes, so replicas that start together
  agree. It is logged at `WARN` and counted.
- The offset is the only thing that is stored per database. It restores with the data, so a restore of a backup that
  includes it needs no action at all, and a restore of one that does not is caught by the check.

This replaces "refuse to start" for the common restore. The refusal of part 1 stays for what an offset cannot fix: a
database whose events are already out of order (see part 3).

Writes that happen before the offset is corrected would be ordered wrong. That is why the correction runs before
the server accepts writes and why every instance runs it at startup (it is idempotent). It is the part to review most
carefully.

Both stores: SQLite has no xid (`sqlite/doc.go`) and is not affected. The archive tables copy `xid` from the live table
(`retention.go`) and need no change.

### 3. Repair of an already broken database, by hand (`feat(cli)`)

A command `sitrep eventstore repair-xids` that does what the script from the incident did, with the same guard rails:
it finds the boundary itself (the last `seq` with an xid at or above `xmax`), writes a dry-run report by default,
backs up the old values, sets the events up to the boundary to one low xid in one transaction, moves stuck cursors and
marks the access handler for rebuild. It never runs by itself. After it, part 1 passes.

It is for databases that were restored before part 2 existed. Once all databases have been through it, it is only a
fallback.

## Alternatives considered

- **UUIDv7 or `seq` as the cursor.** Both are assigned at insert time, not at commit time, so a slow transaction can
  commit after a later one and be skipped. The xid watermark exists to prevent exactly that. A UUID adds clock
  skew and no commit order.
- **A gapless counter under a lock** (append takes a row or advisory lock, assigns `seq`, holds it until commit; cursors
  are plain `seq`, like SQLite). It is restore-proof by construction and removes the xid, but it serialises all event
  writes, needs a new cursor format and a checkpoint migration. Worth a benchmark if the offset turns out to be
  fragile. Not chosen now because the offset fixes the same failure with a much smaller change.
- **Rewriting xids automatically on startup.** Rejected, see non-goals. The offset gives the same result without
  editing history.
- **A safety window** (read only events older than N seconds). Delays every projection and still skips a transaction
  that outlasts the window.

## Tests

All Postgres-only, `-tags integration`, with `pgtest.Pool(t)`:

- Insert events with an explicit `xid` above the counter, then assert the check reports them, a `Version()` bump is
  refused and the old read model stays.
- Same with a cursor ahead of the counter.
- With the offset: insert old events, run the startup correction, append new events and assert `Read` returns all of
  them in `seq` order, the cursor never moves backwards and a rebuild from nothing replays everything.
- Two instances starting together raise the offset once.
- The repair command: dry-run changes nothing, the real run gives 0 unreadable events and correct cursors.

## Rollout and documentation

1. Part 1, released alone. Run the two checks by hand on every database on the cluster first (queries in the
   developer docs), and repair the broken ones with the script or the command of part 3 before deploying.
2. Part 3, then part 2.
3. Developer docs (`docs/development`): why the xid is stored, what a restore does to it, the runbook. Administrator
   docs in `../sitrep.ch/content/docs/`: use `pg_upgrade` where possible, run the check after any dump and restore,
   what the startup error means. Separate pull request there, see that repository's `AGENTS.md`.

## Open questions

- Should the offset be raised automatically at startup (proposed, it only changes a number), or should startup fail
  and ask for `sitrep eventstore bump-xid-epoch`? Automatic is less work for operators; manual means no hidden change.
- Should a broken order stop the server from starting (an `event-store.xid-check: fail` setting)? Part 1 does not:
  it logs, exposes metrics and refuses the rebuilds, which is what limits the damage. Starting is still safe for
  reads, and a server that does not start is its own outage.
- Does anything else read `events.xid` (federation, export)? The first look found only `eventstore.go` and
  `retention.go`, to be confirmed in part 2.
