-- +goose Up
-- The event order (xid, seq) rests on the xid of the Postgres transaction that wrote the event. The counter
-- that issues it belongs to the cluster, not to the data: after a dump and restore into a cluster with a lower
-- counter the stored xids are above anything the cluster issues, so the projector never reads those events.
--
-- The offset is kept in the data, so a backup carries it. Events store the effective xid (the transaction's
-- xid plus the offset) and the projector compares it with the effective watermark, so raising the offset after
-- a restore keeps new events sorted after the old ones. The application raises it at startup, see
-- EnsureXIDEpoch in internal/adapter/outbound/eventstore/postgres/xidepoch.go.
--
-- Postgres only: SQLite orders events by rowid and has no xid. A deliberate exception to the parity of the
-- migration sets (see AGENTS.md).
CREATE TABLE eventsourcing.xid_epoch (
    only_row   boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    xid_offset bigint  NOT NULL DEFAULT 0 CHECK (xid_offset >= 0)
);

INSERT INTO eventsourcing.xid_epoch DEFAULT VALUES;

-- +goose StatementBegin
CREATE FUNCTION eventsourcing.current_xid_offset() RETURNS bigint
    LANGUAGE sql STABLE
    AS $$ SELECT xid_offset FROM eventsourcing.xid_epoch $$;

-- The xid an event gets: the transaction's xid plus the offset.
CREATE FUNCTION eventsourcing.effective_xid() RETURNS xid8
    LANGUAGE sql VOLATILE
    AS $$ SELECT ((pg_current_xact_id())::text::bigint + eventsourcing.current_xid_offset())::text::xid8 $$;

-- Below this, every transaction has finished: the effective form of the xmin of the current snapshot.
CREATE FUNCTION eventsourcing.xid_watermark() RETURNS xid8
    LANGUAGE sql STABLE
    AS $$ SELECT ((pg_snapshot_xmin(pg_current_snapshot()))::text::bigint + eventsourcing.current_xid_offset())::text::xid8 $$;

-- The next effective xid: an event at or above it cannot have been written by this cluster.
CREATE FUNCTION eventsourcing.xid_horizon() RETURNS xid8
    LANGUAGE sql STABLE
    AS $$ SELECT ((pg_snapshot_xmax(pg_current_snapshot()))::text::bigint + eventsourcing.current_xid_offset())::text::xid8 $$;
-- +goose StatementEnd

ALTER TABLE eventsourcing.events ALTER COLUMN xid SET DEFAULT eventsourcing.effective_xid();

-- +goose Down
-- With an offset above zero the stored xids and the projector cursors no longer match the counter: going down
-- would make the events unreadable and let new ones sort behind the cursors. Only right while it is 0.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM eventsourcing.xid_epoch WHERE xid_offset > 0) THEN
        RAISE EXCEPTION 'eventsourcing.xid_epoch holds an offset above 0: stored event xids include it; rolling back would hide events from the projector';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE eventsourcing.events ALTER COLUMN xid SET DEFAULT pg_current_xact_id();

DROP FUNCTION IF EXISTS eventsourcing.xid_horizon();
DROP FUNCTION IF EXISTS eventsourcing.xid_watermark();
DROP FUNCTION IF EXISTS eventsourcing.effective_xid();
DROP FUNCTION IF EXISTS eventsourcing.current_xid_offset();
DROP TABLE IF EXISTS eventsourcing.xid_epoch;
