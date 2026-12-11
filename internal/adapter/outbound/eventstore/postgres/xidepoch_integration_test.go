//go:build integration

package postgres_test

import (
	"context"
	"encoding/binary"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
	"github.com/f-eld-ch/sitrep/internal/testutil/pgtest"
)

// oldCluster is an xid the cluster of a test will not issue: what a restore leaves behind when the counter
// of the old cluster was higher.
const oldCluster = "90000000000"

type epochEnv struct {
	pool  *pgxpool.Pool
	store *postgres.EventStore
	tx    *postgres.Transactor
}

func newEpochEnv(t *testing.T) *epochEnv {
	t.Helper()

	pool := pgtest.Pool(t)

	return &epochEnv{pool: pool, store: postgres.NewEventStore(pool), tx: postgres.NewTransactor(pool)}
}

// write appends one incident and returns the seq of its event.
func (e *epochEnv) write(t *testing.T) int64 {
	t.Helper()

	newIncident(t, e.store, e.tx, nil)

	var seq int64

	require.NoError(t, e.pool.QueryRow(t.Context(), `SELECT max(seq) FROM eventsourcing.events`).Scan(&seq))

	return seq
}

// restored makes every event so far look as if it came from a cluster with a higher counter.
func (e *epochEnv) restored(t *testing.T) {
	t.Helper()

	_, err := e.pool.Exec(t.Context(), `UPDATE eventsourcing.events SET xid = $1::text::xid8`, oldCluster)
	require.NoError(t, err)
}

func (e *epochEnv) offset(t *testing.T) int64 {
	t.Helper()

	var off int64

	require.NoError(t, e.pool.QueryRow(t.Context(), `SELECT xid_offset FROM eventsourcing.xid_epoch`).Scan(&off))

	return off
}

// readAll reads the event log the way the projector does.
func (e *epochEnv) readAll(t *testing.T) []eventsourcing.Event {
	t.Helper()

	var (
		all    []eventsourcing.Event
		cursor outbound.Cursor
	)

	for {
		events, next, err := e.store.Read(t.Context(), cursor, 100)
		require.NoError(t, err)

		if len(events) == 0 {
			return all
		}

		all, cursor = append(all, events...), next
	}
}

func (e *epochEnv) unreadable(t *testing.T) int64 {
	t.Helper()

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)

	return report.Unreadable
}

func TestXIDEpoch_StartsAtZeroAndEventsStoreTheEffectiveXID(t *testing.T) {
	e := newEpochEnv(t)

	assert.Zero(t, e.offset(t))

	res, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	assert.False(t, res.Bumped)
	assert.False(t, res.Blocked)
	assert.Zero(t, res.Offset)

	e.write(t)

	// With the offset at 0 the effective xid is the transaction's own, and below what the cluster issues next.
	assert.Zero(t, e.unreadable(t))
	assert.Len(t, e.readAll(t), 2)
}

func TestXIDEpoch_RaisedAfterARestore_NewEventsSortAfterTheOldOnes(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)
	e.write(t)
	e.restored(t)

	require.EqualValues(t, 4, e.unreadable(t), "the old events are above the counter of this cluster")
	require.Empty(t, e.readAll(t), "so the projector cannot read them")

	res, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	assert.True(t, res.Bumped)
	assert.False(t, res.Blocked)
	assert.Greater(t, res.Offset, int64(90_000_000_000), "the offset lifts the next xid above every stored one")
	assert.Equal(t, res.Offset, e.offset(t))

	e.write(t)

	events := e.readAll(t)
	require.Len(t, events, 6, "the old events are readable now, and the new one is read after them")

	assert.Zero(t, e.unreadable(t))

	var inOrder bool

	require.NoError(t, e.pool.QueryRow(t.Context(), `
		SELECT bool_and(by_xid = by_seq) FROM (
		  SELECT row_number() OVER (ORDER BY xid, seq) AS by_xid, row_number() OVER (ORDER BY seq) AS by_seq
		    FROM eventsourcing.events) o`).Scan(&inOrder))
	assert.True(t, inOrder, "the order by (xid, seq) is the order of writing")

	// Idempotent: nothing left to do.
	again, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)
	assert.False(t, again.Bumped)
	assert.Equal(t, res.Offset, again.Offset)
}

func TestXIDEpoch_NotRaisedWhenEventsWereWrittenAfterTheRestore(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)
	e.write(t) // written after the restore: low xid, higher seq

	res, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	assert.False(t, res.Bumped)
	assert.True(t, res.Blocked, "raising the offset would hide the inversion, not repair it")
	assert.EqualValues(t, 2, res.LateEvents)
	assert.Zero(t, e.offset(t))
	assert.EqualValues(t, 2, e.unreadable(t), "the check of the projector still sees the problem")
}

func TestXIDEpoch_RaisedForACursorAheadOfTheCounter(t *testing.T) {
	e := newEpochEnv(t)

	last := e.write(t)

	// A cursor restored with the data: ahead of the counter, at the end of the log.
	cursor := make([]byte, 16)
	binary.BigEndian.PutUint64(cursor[:8], 90_000_000_000)
	binary.BigEndian.PutUint64(cursor[8:], uint64(last)) //nolint:gosec // a seq is positive

	_, err := e.pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.projection_checkpoint (name, version, cursor) VALUES ('readmodel.ahead', 1, $1)`, cursor)
	require.NoError(t, err)

	res, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	assert.True(t, res.Bumped)
	assert.Greater(t, res.Offset, int64(90_000_000_000))

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)
	assert.True(t, report.OK(), report.Summary())
}

func TestXIDEpoch_ReplicasStartingTogetherRaiseItOnce(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)

	const replicas = 6

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		bumped int
		errs   []error
		offs   = map[int64]bool{}
	)

	for range replicas {
		wg.Go(func() {
			res, err := postgres.EnsureXIDEpoch(context.Background(), e.pool)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				errs = append(errs, err)

				return
			}

			offs[res.Offset] = true

			if res.Bumped {
				bumped++
			}
		})
	}

	wg.Wait()
	require.Empty(t, errs)

	assert.Equal(t, 1, bumped, "one replica raises it, the others find it done")
	assert.Len(t, offs, 1, "and all of them end up with the same offset")
}

func TestXIDEpoch_ASecondRestoreRaisesItAgain(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)

	first, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)
	require.True(t, first.Bumped)

	e.write(t)

	// Another restore: everything is above the counter again, by more than the first time.
	_, err = e.pool.Exec(
		t.Context(),
		`UPDATE eventsourcing.events SET xid = ($1::bigint + seq)::text::xid8`,
		int64(900_000_000_000),
	)
	require.NoError(t, err)

	second, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	assert.True(t, second.Bumped)
	assert.Greater(t, second.Offset, first.Offset)
	assert.Equal(t, first.Offset, second.Previous)
	assert.Zero(t, e.unreadable(t))
	assert.Len(t, e.readAll(t), 4)
}

func TestXIDEpoch_AnInsertThatNamesNoXIDGetsTheEffectiveOne(t *testing.T) {
	// The default of the column is what applies the offset, so an insert that names no xid is covered,
	// whichever code path wrote it.
	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)

	_, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)

	_, err = e.pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at)
		VALUES ('Incident', $1, 1, 'Opened', '{}', '{}', now())`, uuid.New())
	require.NoError(t, err)

	assert.Zero(t, e.unreadable(t))
	assert.Len(t, e.readAll(t), 3)
}

// A replica that still serves while another one starts can have an insert in flight. Its xid was taken with
// the old offset, so raising the offset around it would hide an event that sorts behind the restored cursors.
func TestXIDEpoch_WaitsForAnInFlightWriterAndSeesItsEvent(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)

	writer, err := e.pool.Begin(t.Context())
	require.NoError(t, err)

	defer func() { _ = writer.Rollback(t.Context()) }()

	_, err = writer.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at)
		VALUES ('Incident', $1, 1, 'Opened', '{}', '{}', now())`, uuid.New())
	require.NoError(t, err)

	type outcome struct {
		res postgres.XIDEpoch
		err error
	}

	done := make(chan outcome, 1)

	go func() {
		res, err := postgres.EnsureXIDEpoch(context.Background(), e.pool)
		done <- outcome{res, err}
	}()

	select {
	case <-done:
		require.FailNow(t, "the offset was decided while a writer was still in flight")
	case <-time.After(500 * time.Millisecond):
	}

	require.NoError(t, writer.Commit(t.Context()))

	got := <-done
	require.NoError(t, got.err)

	assert.False(t, got.res.Bumped, "raising the offset would hide the event the writer committed")
	assert.True(t, got.res.Blocked)
	assert.EqualValues(t, 1, got.res.LateEvents)
	assert.Zero(t, e.offset(t))
}

// A healthy start must not take a lock that makes writers wait.
func TestXIDEpoch_ADatabaseWithNothingToDoDoesNotBlockWriters(t *testing.T) {
	e := newEpochEnv(t)

	e.write(t)

	writer, err := e.pool.Begin(t.Context())
	require.NoError(t, err)

	defer func() { _ = writer.Rollback(t.Context()) }()

	_, err = writer.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at)
		VALUES ('Incident', $1, 1, 'Opened', '{}', '{}', now())`, uuid.New())
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	res, err := postgres.EnsureXIDEpoch(ctx, e.pool)
	require.NoError(t, err, "it returns while the insert is still open")
	assert.False(t, res.Bumped)
}

// A transaction that took its xid long ago and inserts only after the offset was raised stores its raw xid
// plus the new offset. The offset rests on the oldest running transaction, not on a fixed margin, so even such
// a writer sorts after the restored events. The margin is set to 0 to show that it is not what carries this.
func TestXIDEpoch_AWriterThatTookItsXIDBeforeTheBumpStillSortsAfterTheRestoredEvents(t *testing.T) {
	defer postgres.SetXIDEpochMargin(0)()

	e := newEpochEnv(t)

	e.write(t)
	e.restored(t)

	writer, err := e.pool.Begin(t.Context())
	require.NoError(t, err)

	defer func() { _ = writer.Rollback(t.Context()) }()

	// The transaction has its xid, and has not touched the events yet (the message counter does this).
	_, err = writer.Exec(t.Context(), `SELECT pg_current_xact_id()`)
	require.NoError(t, err)

	// The cluster moves on, so that the xid of the writer is far below the xmax.
	for range 2000 {
		_, err = e.pool.Exec(t.Context(), `SELECT pg_current_xact_id()`)
		require.NoError(t, err)
	}

	res, err := postgres.EnsureXIDEpoch(t.Context(), e.pool)
	require.NoError(t, err)
	require.True(t, res.Bumped)

	_, err = writer.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at)
		VALUES ('Incident', $1, 1, 'Opened', '{}', '{}', now())`, uuid.New())
	require.NoError(t, err)
	require.NoError(t, writer.Commit(t.Context()))

	var after bool

	require.NoError(t, e.pool.QueryRow(t.Context(), `
		SELECT xid > $1::text::xid8 FROM eventsourcing.events ORDER BY seq DESC LIMIT 1`, oldCluster).Scan(&after))
	assert.True(t, after, "the late writer is not behind the events of the old cluster")
	assert.Zero(t, e.unreadable(t))
}
