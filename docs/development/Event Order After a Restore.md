# Event order after a database restore

The Postgres event store orders events by `(xid, seq)`. The projector reads them in that order and only those
whose `xid` is below the watermark (`eventsourcing.xid_watermark()`, the `xmin` of the current snapshot plus the
stored offset, see below), so it never skips a transaction that has not committed yet
(`internal/adapter/outbound/eventstore/postgres/eventstore.go`, `Read`).

The `xid` is the id of the Postgres transaction that wrote the event. It is stored in
`eventsourcing.events.xid`, but the counter that issues it belongs to the **cluster**, not to the data.

## What goes wrong

A dump and restore into a new cluster (a major upgrade done with `pg_dump`, a move to a new host) copies the
stored `xid` values and restarts the counter at a low number. Afterwards:

- Events written before the restore carry xids above anything this cluster has issued. To the projector they
  come from transactions that have not committed yet, so it never reads them.
- A projector cursor restored with the data (`eventsourcing.projection_checkpoint.cursor`) can point beyond every
  event written after the restore, so those are never read either.

Nothing fails at that moment: the read models were restored with the data. The damage shows up at the next
projection rebuild (a `Version()` bump of a handler, or retention archiving incidents). The rebuild truncates the
read model and replays only the events it can read. This happened in release 26.12.1 after an upgrade from
Postgres 18 to 19: `readmodel.access` was rebuilt from 4 of 9635 events, and the incidents without a row in
`readmodel.incident_access_mode` returned `NOT_FOUND` for their messages and resources.

`pg_upgrade` keeps the counter and does not cause this.

## What the application does

`projection.CheckXIDs` compares the stored xids with `pg_snapshot_xmax`, the next xid the cluster will assign.
An event or a cursor at or above it cannot come from this cluster's lifetime. That holds whatever transactions
are in flight, so the check needs no time window.

- **When it starts leading** the projector runs the check before its first catch-up and logs the problem at
  ERROR level. When everything is fine it logs `event order checked: every event is readable by this projector`
  (INFO) instead, so a healthy start is visible too. It never stops the server: the damage is limited by refusing
  the rebuild below, and the problem stays visible in the logs and the metrics.
- **Order within a stream.** The counter catching up does not repair the order: a restored `Opened` at xid 1000
  and a later `Renamed` at xid 901 look fine once the counter passes 1000, but a replay applies the rename first and
  loses it. The check therefore also looks for streams in which an event has a higher xid than the event with the
  next version (`misordered_streams`, with an example stream). This pass visits every event once, so it runs when
  a leadership starts, before a rebuild, and while a problem exists or a handler waits, not every minute on a
  healthy database. It does not see order problems across different streams.
- **Before a rebuild** the projector runs the check again. If it fails, the handler is **not** reset: its read
  model is kept as it is, nothing is applied to it, and the error `refusing to rebuild the read model` is logged.
  This is always on. The handler is rebuilt automatically, within a minute, once the check passes again.
- **While it leads** the projector looks again every minute as long as a problem exists or a handler waits, and
  logs the problem at most once an hour.
- **Metrics** (OTel): `eventstore.unreadable_events`, `eventstore.cursors_ahead` and `eventstore.misordered_streams` (gauges, reported by the
  leader), `projector.rebuilds.refused` (counter, by handler).

## What a refused rebuild means for access

A parked handler applies nothing until the order is repaired, **including `readmodel.access`**. Role
revocations and group-member removals that commit meanwhile reach the event store but not `access_policy`, so
the access checkers keep authorizing from the rows they have: a revoked user keeps access until the repair. The
alternative, failing closed, would deny every user for as long as events are unreadable, which is the outage
this guard exists to prevent. The window is bounded by the repair and announced by the ERROR log and the gauges,
so treat a refused rebuild as urgent, and repair before anyone is revoked.

## Finding out where it applies

Look for the error log line `the event store holds events this projector cannot read` (when the projector starts
leading, and then at most hourly) and for `refusing to rebuild the read model`, and alert on the gauges
(`eventstore.unreadable_events`, `eventstore.cursors_ahead`, `eventstore.misordered_streams`). The gauge
`eventstore.xid_offset` shows the offset in use. By hand, per database:

```sql
SELECT xid_offset, eventsourcing.xid_watermark() AS watermark, eventsourcing.xid_horizon() AS horizon
  FROM eventsourcing.xid_epoch;

SELECT count(*), min(seq), max(seq) FROM eventsourcing.events
 WHERE xid >= eventsourcing.xid_horizon();

SELECT count(DISTINCT (a.stream_type, a.stream_id)) AS misordered_streams
  FROM eventsourcing.events a
  JOIN eventsourcing.events b ON b.stream_type = a.stream_type AND b.stream_id = a.stream_id AND b.version = a.version + 1
 WHERE a.xid > b.xid;

SELECT name, ('x' || encode(substring(cursor FROM 1 FOR 8), 'hex'))::bit(64)::bigint AS cursor_xid
  FROM eventsourcing.projection_checkpoint WHERE cursor IS NOT NULL;
```

The queries use the effective xid (the transaction id plus the stored offset, see below), the same numbers the
projector compares. Raw `pg_snapshot_xmax` would call healthy events unreadable once the offset was raised. The
cursor xids are effective too.

All databases of a cluster share one counter, so after a cluster-wide restore every database can be affected.

## The offset: preventing it

`eventsourcing.xid_epoch` holds one number, `xid_offset`, in the database, so a backup carries it. The stored
xid of an event is the **effective xid**: the transaction id plus the offset (`eventsourcing.effective_xid()`, the
default of `events.xid`, so every insert path is covered). Reads compare against `xid_watermark()`, which adds
the offset to the snapshot `xmin` the same way.

At startup `postgres.EnsureXIDEpoch` (called from the stack builder, under a row lock so replicas starting
together raise it once) looks for events and cursors at or above the next effective xid. If it finds some, it
raises the offset to `highest - xmin + 1 + 1,000,000`, so everything written from then on sorts after what the
restore brought along. `xmin` is the oldest transaction still running: one that already has its xid takes the new
offset when it inserts, and must still end up above the old events. It logs a WARN with the old and the new offset. The offset only grows.

It does **not** raise the offset when events were written after the restore and before the first start with this
version: those have low xids and higher seqs than the old events, and raising the offset would hide that
inversion instead of repairing it. The result is `Blocked`, an ERROR is logged, and the checks above keep
reporting the problem and refusing rebuilds. Those events have to be renumbered by an operator first (burn xids
until the counter passes the old maximum, then renumber only the post-restore events), after a backup.

Metric: `eventstore.xid_offset` (gauge). The log lines carry `xid_offset`.

## Known limits of the offset

Telling events written after a restore from events of the old cluster is a heuristic: `EnsureXIDEpoch` takes the
last event (or cursor) at or above the next xid as the end of the old cluster's evidence, and counts events with a
higher `seq` and an xid below it as written after the restore. Two cases are not exact:

- Events that are already unreadable can be out of order among themselves (two restores with writes in between).
  The offset is raised above all of them, but the stored order between those events stays what it was.
- A backup taken while transactions were interleaving inserts can hold an event with a lower xid and a higher
  `seq` than an unreadable one. That reads as "written after the restore": the offset is not raised (`Blocked`), an
  ERROR is logged, and the #2253 checks keep refusing rebuilds. It fails safe: nothing is hidden, the operator
  has to look.

A persisted boundary (for example the system identifier of the cluster and the highest `seq` seen, recorded at
each startup) would replace the heuristic, but only for restores that follow a start of this version, and it
needs state and a migration for a rare case. It is not built; revisit it if `Blocked` shows up in practice.

Migrations run before the offset is checked, and `00026_nachrichtenkarte` writes events. A backup older than that
schema, restored into a cluster with a lower counter, therefore gets those events with low xids: the offset is
`Blocked` and they have to be renumbered by hand. Restore such a backup with the release it was taken with (or
one that has this migration applied), start it once, then upgrade. A bootstrap step is not worth it for a backup
that old.

Restore, then start the application before anything else writes events. The offset is checked at startup only,
so restart the application after a restore under a running instance.

## When restoring a database

1. Prefer `pg_upgrade` for major upgrades (or restore and start the application before anything writes events, so the offset can be raised).
2. After a dump and restore, look for those log lines after the first start, or run the queries above.
3. If it reports a problem, do not release a handler version bump until it is repaired.
