//go:build integration

package projection_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
)

// farFuture is an xid this cluster will not issue in a test: what a restore leaves behind when the old
// cluster's counter was higher.
const farFuture = "90000000000"

// fromAnotherCluster gives the events of an incident a transaction id the cluster has not issued, like a
// restore does. It returns their seq numbers.
func (e *env) fromAnotherCluster(t *testing.T, id string) []int64 {
	t.Helper()

	rows, err := e.pool.Query(t.Context(),
		`UPDATE eventsourcing.events SET xid = $2::text::xid8 WHERE stream_id = $1 RETURNING seq`, id, farFuture)
	require.NoError(t, err)

	defer rows.Close()

	var seqs []int64

	for rows.Next() {
		var seq int64
		require.NoError(t, rows.Scan(&seq))

		seqs = append(seqs, seq)
	}

	require.NoError(t, rows.Err())
	require.NotEmpty(t, seqs)

	return seqs
}

// repaired puts the events of an incident back to a transaction id of this cluster.
func (e *env) repaired(t *testing.T, id string) {
	t.Helper()

	_, err := e.pool.Exec(t.Context(), `UPDATE eventsourcing.events SET xid = '3'::xid8 WHERE stream_id = $1`, id)
	require.NoError(t, err)
}

func TestCheckXIDs_HealthyDatabaseIsOK(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")
	e.appendIncident(t, "two")

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)

	assert.True(t, report.OK(), report.Summary())
	assert.Positive(t, report.MaxXID, "events exist")
	assert.Less(t, report.MaxXID, report.Xmax, "every stored xid is one this cluster has issued")
	assert.Zero(t, report.Unreadable)
	assert.Empty(t, report.AheadCursors)
	assert.Empty(t, report.Summary())
}

func TestCheckXIDs_FindsEventsFromAnotherCluster(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "written here")
	old := e.appendIncident(t, "from the old cluster")
	seqs := e.fromAnotherCluster(t, old.String())

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)

	assert.False(t, report.OK())
	assert.Equal(t, int64(len(seqs)), report.Unreadable)
	assert.Equal(t, seqs[0], report.MinSeq)
	assert.Equal(t, seqs[len(seqs)-1], report.MaxSeq)
	assert.Contains(t, report.Summary(), "this cluster has not issued")
}

func TestCheckXIDs_FindsACursorAheadOfTheCounter(t *testing.T) {
	e := newEnv(t)

	cursor := make([]byte, 16)
	binary.BigEndian.PutUint64(cursor[:8], 90_000_000_000)
	binary.BigEndian.PutUint64(cursor[8:], 7)

	_, err := e.pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.projection_checkpoint (name, version, cursor) VALUES ('readmodel.ahead', 1, $1)`, cursor)
	require.NoError(t, err)

	// A cursor below the counter, and one that is empty, are fine.
	_, err = e.pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.projection_checkpoint (name, version, cursor) VALUES ('readmodel.fine', 1, $1), ('readmodel.fresh', 1, NULL)`,
		append(make([]byte, 7), 1, 0, 0, 0, 0, 0, 0, 0, 1))
	require.NoError(t, err)

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)

	assert.False(t, report.OK())
	assert.Equal(t, []string{"readmodel.ahead"}, report.AheadCursors)
	assert.Contains(t, report.Summary(), "readmodel.ahead")
}

// bumped is the handler of a release that changed its Version().
type bumped struct{ projection.Handler }

func (b bumped) Version() int { return b.Handler.Version() + 1 }

func (e *env) storedVersion(t *testing.T, name string) int {
	t.Helper()

	var v int

	require.NoError(t, e.pool.QueryRow(t.Context(),
		`SELECT version FROM eventsourcing.projection_checkpoint WHERE name = $1`, name).Scan(&v))

	return v
}

// The outage this guards against: a release bumps a handler version, the rebuild truncates the read model
// and replays only the events the projector can read.
func TestProjector_RefusesARebuildWhileEventsAreUnreadable_AndRebuildsOnceRepaired(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "stays readable")
	old := e.appendIncident(t, "written before the restore")

	// The release before: the read model is complete.
	stop := run(t, e.projector())

	require.Eventually(t, func() bool { return e.incidentRows(t) == 2 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	handler := projection.NewIncidentHandler(e.pool)
	before := e.storedVersion(t, handler.Name())

	// The restore: one incident's events carry a transaction id this cluster has not issued.
	e.fromAnotherCluster(t, old.String())

	// The next release bumps the handler. Without the guard the read model would be emptied and refilled
	// from one incident.
	stop = run(t, e.projectorWith([]projection.Handler{bumped{handler}},
		projection.WithXIDCheckInterval(fast)))

	require.Never(t, func() bool { return e.incidentRows(t) != 2 }, 500*time.Millisecond, 20*time.Millisecond,
		"the read model is kept while events are unreadable")
	assert.Equal(
		t,
		before,
		e.storedVersion(t, handler.Name()),
		"the version is not advanced: the rebuild did not happen",
	)

	// The operator repairs the order. The projector notices without a restart and rebuilds.
	e.repaired(t, old.String())

	require.Eventually(
		t,
		func() bool { return e.storedVersion(t, handler.Name()) == before+1 },
		patience,
		20*time.Millisecond,
		"the parked handler is rebuilt once the events are readable",
	)
	// The version is stored before the replay, so the rows follow.
	require.Eventually(t, func() bool { return e.incidentRows(t) == 2 }, patience, 20*time.Millisecond,
		"the rebuilt read model holds every incident")

	require.ErrorIs(t, stop(), context.Canceled)
}

func TestProjector_RebuildsAsUsualWhenEveryEventIsReadable(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")
	e.appendIncident(t, "two")

	stop := run(t, e.projector())

	require.Eventually(t, func() bool { return e.incidentRows(t) == 2 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	handler := projection.NewIncidentHandler(e.pool)
	before := e.storedVersion(t, handler.Name())

	stop = run(t, e.projectorWith([]projection.Handler{bumped{handler}}))

	require.Eventually(
		t,
		func() bool { return e.storedVersion(t, handler.Name()) == before+1 },
		patience,
		20*time.Millisecond,
	)
	require.Eventually(t, func() bool { return e.incidentRows(t) == 2 }, patience, 20*time.Millisecond,
		"the version is stored before the replay, so the rows follow")

	require.ErrorIs(t, stop(), context.Canceled)
}

// logBuffer collects log output from several goroutines.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.buf.Write(p)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.buf.String()
}

// captureLogs replaces the default logger, which a projector takes when it is created, so call it first.
func captureLogs(t *testing.T) *logBuffer {
	t.Helper()

	out := &logBuffer{}
	previous := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return out
}

func TestProjector_LogsTheResultOfTheEventOrderCheckWhenItStartsLeading(t *testing.T) {
	t.Run("every event readable", func(t *testing.T) {
		logs := captureLogs(t)
		e := newEnv(t)

		e.appendIncident(t, "one")

		stop := run(t, e.projector())

		require.Eventually(t, func() bool { return e.incidentRows(t) == 1 }, patience, 20*time.Millisecond)
		require.Contains(t, logs.String(), "every event is readable by this projector")
		require.Contains(t, logs.String(), "max_event_xid=")
		require.Contains(t, logs.String(), "unreadable_events=0")
		assert.NotContains(t, logs.String(), "cannot read")

		require.ErrorIs(t, stop(), context.Canceled)
	})

	t.Run("events from another cluster", func(t *testing.T) {
		logs := captureLogs(t)
		e := newEnv(t)

		e.fromAnotherCluster(t, e.appendIncident(t, "from the old cluster").String())

		stop := run(t, e.projector())

		require.Eventually(t, func() bool { return bytes.Contains([]byte(logs.String()), []byte("cannot read")) },
			patience, 20*time.Millisecond)
		assert.NotContains(t, logs.String(), "every event is readable")

		require.ErrorIs(t, stop(), context.Canceled)
	})
}

// A deployment that bumps a handler version checks the event order while it initialises the checkpoints.
// That check must not hide the startup result from the log.
func TestProjector_LogsTheStartupResultWhenAHandlerIsRebuilt(t *testing.T) {
	logs := captureLogs(t)
	e := newEnv(t)

	e.appendIncident(t, "one")

	stop := run(t, e.projector())

	require.Eventually(t, func() bool { return e.incidentRows(t) == 1 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	before := strings.Count(logs.String(), "every event is readable by this projector")

	handler := projection.NewIncidentHandler(e.pool)
	stop = run(t, e.projectorWith([]projection.Handler{bumped{handler}}))

	require.Eventually(t, func() bool {
		return strings.Count(logs.String(), "every event is readable by this projector") > before
	}, patience, 20*time.Millisecond)

	require.ErrorIs(t, stop(), context.Canceled)
}

// A handler whose rebuild was refused still holds the cursor of the old version. It has not caught up with
// anything, so a progress check must not say it has.
func TestProjector_AppliedIsFalseForAHandlerWhoseRebuildWasRefused(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "stays readable")
	old := e.appendIncident(t, "written before the restore")

	handler := projection.NewIncidentHandler(e.pool)

	stop := run(t, e.projector())

	// The projector stores the cursor after it applied the batch, so the rows can be visible a moment before
	// the checkpoint is. Stopping in between would leave the cursor empty.
	require.Eventually(t, func() bool {
		if e.incidentRows(t) != 2 {
			return false
		}

		var stored []byte

		err := e.pool.QueryRow(t.Context(),
			`SELECT cursor FROM eventsourcing.projection_checkpoint WHERE name = $1`, handler.Name()).Scan(&stored)

		return err == nil && len(stored) > 0
	}, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	var cursor []byte

	require.NoError(t, e.pool.QueryRow(t.Context(),
		`SELECT cursor FROM eventsourcing.projection_checkpoint WHERE name = $1`, handler.Name()).Scan(&cursor))
	require.NotEmpty(t, cursor)

	e.fromAnotherCluster(t, old.String())

	p := e.projectorWith([]projection.Handler{bumped{handler}}, projection.WithXIDCheckInterval(fast))
	stop = run(t, p)

	require.Never(t, func() bool {
		done, err := p.Applied(t.Context(), cursor)

		return err != nil || done
	}, 500*time.Millisecond, 20*time.Millisecond, "the handler is parked, so nothing is applied")

	e.repaired(t, old.String())

	require.Eventually(t, func() bool {
		// The repair moved the old events, so the cursor of the rebuilt projection is another one.
		var now []byte

		if err := e.pool.QueryRow(
			t.Context(),
			`SELECT cursor FROM eventsourcing.projection_checkpoint WHERE name = $1`,
			handler.Name(),
		).Scan(&now); err != nil || len(now) == 0 {
			return false
		}

		done, err := p.Applied(t.Context(), now)

		return err == nil && done
	}, patience, 20*time.Millisecond, "after the rebuild it has caught up")

	require.ErrorIs(t, stop(), context.Canceled)
}

// Retention archived incidents but the rebuild that removes them from the read models was refused. It is
// done once the order is repaired, without another archive or a version bump.
func TestProjector_RetriesARefusedRetentionRebuildOnceRepaired_EvenAfterARestart(t *testing.T) {
	logs := captureLogs(t)
	e := newEnv(t)

	e.appendIncident(t, "stays readable")
	old := e.appendIncident(t, "written before the restore")

	stop := run(t, e.projector())

	require.Eventually(t, func() bool { return e.incidentRows(t) == 2 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	e.fromAnotherCluster(t, old.String())

	var calls atomic.Int32

	archive := func(context.Context) (bool, error) { return calls.Add(1) == 1, nil }

	stop = run(t, e.projector(projection.WithRetention(archive), projection.WithXIDCheckInterval(fast)))

	require.Eventually(t, func() bool { return strings.Contains(logs.String(), "refusing to rebuild") },
		patience, 20*time.Millisecond)

	handler := projection.NewIncidentHandler(e.pool)

	built := e.storedVersion(t, handler.Name())

	require.True(t, e.rebuildRequired(t, handler.Name()), "the obligation is stored")
	require.Equal(t, handler.Version(), built, "next to the version that was last built")
	require.Equal(t, 2, e.incidentRows(t), "and the read model is kept while events are unreadable")

	// The leader goes away, another one starts: it must know without having seen the archive.
	require.ErrorIs(t, stop(), context.Canceled)

	stop = run(t, e.projector(projection.WithXIDCheckInterval(fast)))

	require.Never(t, func() bool { return !e.rebuildRequired(t, handler.Name()) },
		300*time.Millisecond, 20*time.Millisecond, "nothing is rebuilt while events are unreadable")

	e.repaired(t, old.String())

	require.Eventually(t, func() bool { return !e.rebuildRequired(t, handler.Name()) },
		patience, 20*time.Millisecond, "the refused rebuild is done after the repair, by the new leader")
	assert.Equal(t, built, e.storedVersion(t, handler.Name()))

	require.ErrorIs(t, stop(), context.Canceled)
}

func (e *env) rebuildRequired(t *testing.T, name string) bool {
	t.Helper()

	var required bool

	require.NoError(t, e.pool.QueryRow(t.Context(),
		`SELECT rebuild_required FROM eventsourcing.projection_checkpoint WHERE name = $1`, name).Scan(&required))

	return required
}

// A rebuild that waits for the event order to be repaired must not open the door to a rolling deploy
// going backwards: a replica with older handler code still sees the projection as ahead of it.
func TestProjector_OlderBuildYieldsWhileARebuildIsRequired(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")

	handler := projection.NewIncidentHandler(e.pool)

	stop := run(t, e.projectorWith([]projection.Handler{bumped{handler}}))

	require.Eventually(t, func() bool { return e.incidentRows(t) == 1 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	_, err := e.pool.Exec(t.Context(),
		`UPDATE eventsourcing.projection_checkpoint SET rebuild_required = true WHERE name = $1`, handler.Name())
	require.NoError(t, err)

	err = e.projector().CatchUp(t.Context())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ahead of this build")
	assert.True(t, e.rebuildRequired(t, handler.Name()), "the older build left the obligation alone")
	assert.Equal(t, 1, e.incidentRows(t), "and the read model")
}

// The archive commits before the rebuild it needs. A leader that stops in between must leave the obligation
// behind, so the next one rebuilds.
func TestProjector_RetentionRecordsTheRebuildBeforeItArchives(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")

	handler := projection.NewIncidentHandler(e.pool)

	var sawFlag atomic.Bool

	archived := make(chan struct{})

	// Archives, then the leader goes away before the rebuild can start.
	archive := func(ctx context.Context) (bool, error) {
		sawFlag.Store(e.rebuildRequiredNow(ctx, handler.Name()))
		close(archived)

		<-ctx.Done()

		return true, nil
	}

	stop := run(t, e.projector(projection.WithRetention(archive)))

	<-archived

	require.True(t, sawFlag.Load(), "the flag is stored before the archive runs")
	require.Error(t, stop())
	require.True(t, e.rebuildRequired(t, handler.Name()), "and is still there when the rebuild never happened")

	built := e.storedVersion(t, handler.Name())

	stop = run(t, e.projector())

	require.Eventually(t, func() bool { return !e.rebuildRequired(t, handler.Name()) },
		patience, 20*time.Millisecond, "the next leader rebuilds")
	assert.Equal(t, built, e.storedVersion(t, handler.Name()))

	require.ErrorIs(t, stop(), context.Canceled)
}

// When retention archives nothing, nothing has to be rebuilt: the flags are cleared again, also when the
// leader is being shut down.
func TestProjector_RetentionThatArchivesNothingLeavesNoFlag(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")

	handler := projection.NewIncidentHandler(e.pool)

	archive := func(ctx context.Context) (bool, error) {
		<-ctx.Done() // shut down while retention runs

		return false, nil
	}

	started := make(chan struct{})

	stop := run(t, e.projector(projection.WithRetention(func(ctx context.Context) (bool, error) {
		close(started)

		return archive(ctx)
	})))

	<-started

	require.Error(t, stop())
	assert.False(
		t,
		e.rebuildRequired(t, handler.Name()),
		"no rebuild is left behind for an archive that did not happen",
	)
}

// rebuildRequiredNow is for callbacks that run on the projector goroutine and have no test context.
func (e *env) rebuildRequiredNow(ctx context.Context, name string) bool {
	var required bool

	_ = e.pool.QueryRow(ctx,
		`SELECT rebuild_required FROM eventsourcing.projection_checkpoint WHERE name = $1`, name).Scan(&required)

	return required
}

// An error can hide an archive that did commit (the acknowledgement was lost). Only a confirmed "nothing
// archived" may clear the flags; after an error the next leader rebuilds.
func TestProjector_RetentionThatFailsKeepsTheRebuildFlag(t *testing.T) {
	e := newEnv(t)

	e.appendIncident(t, "one")

	handler := projection.NewIncidentHandler(e.pool)

	failed := make(chan struct{})

	stop := run(t, e.projector(projection.WithRetention(func(context.Context) (bool, error) {
		defer close(failed)

		return false, errors.New("commit acknowledgement lost")
	})))

	<-failed

	require.Error(t, stop())
	require.True(t, e.rebuildRequired(t, handler.Name()), "the outcome is unknown, so the rebuild stays required")

	stop = run(t, e.projector())

	require.Eventually(t, func() bool { return !e.rebuildRequired(t, handler.Name()) },
		patience, 20*time.Millisecond, "the next leader rebuilds")

	require.ErrorIs(t, stop(), context.Canceled)
}

// misorder adds an event to an incident stream with a lower xid than the first: a change written after
// a restore, behind the events that were restored. Every xid is below the counter, so only the order shows it.
func (e *env) misorder(t *testing.T, id string) {
	t.Helper()

	_, err := e.pool.Exec(t.Context(), `
		INSERT INTO eventsourcing.events (stream_type, stream_id, version, event_type, data, metadata, occurred_at, xid)
		SELECT 'Incident', stream_id, max(version) + 1, 'Renamed', '{}', '{}', now(), '3'::xid8
		  FROM eventsourcing.events WHERE stream_id = $1 GROUP BY stream_id`, id)
	require.NoError(t, err)
}

func (e *env) unmisorder(t *testing.T, id string) {
	t.Helper()

	_, err := e.pool.Exec(t.Context(),
		`DELETE FROM eventsourcing.events WHERE stream_id = $1 AND event_type = 'Renamed'`, id)
	require.NoError(t, err)
}

// The counter catching up does not repair the order: a rename with a lower xid than the creation of its
// incident would be replayed before the incident exists.
func TestCheckXIDs_FindsAStreamWhoseEventsAreOutOfOrder(t *testing.T) {
	e := newEnv(t)

	id := e.appendIncident(t, "one").String()

	report, err := projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)
	require.True(t, report.OK())

	e.misorder(t, id)

	report, err = projection.CheckXIDs(t.Context(), e.pool)
	require.NoError(t, err)

	assert.False(t, report.OK())
	assert.Zero(t, report.Unreadable, "the counter is fine")
	assert.EqualValues(t, 1, report.MisorderedStreams)
	assert.Contains(t, report.Example, id)
	assert.Contains(t, report.Summary(), "out of order")
}

func TestProjector_RefusesARebuildWhileAStreamIsOutOfOrder_EvenWhenTheCounterIsFine(t *testing.T) {
	e := newEnv(t)

	id := e.appendIncident(t, "one").String()

	stop := run(t, e.projector())

	require.Eventually(t, func() bool { return e.incidentRows(t) == 1 }, patience, 20*time.Millisecond)
	require.ErrorIs(t, stop(), context.Canceled)

	handler := projection.NewIncidentHandler(e.pool)
	before := e.storedVersion(t, handler.Name())

	e.misorder(t, id)

	stop = run(t, e.projectorWith([]projection.Handler{bumped{handler}}, projection.WithXIDCheckInterval(fast)))

	require.Never(t, func() bool { return e.storedVersion(t, handler.Name()) != before },
		500*time.Millisecond, 20*time.Millisecond, "the rebuild is refused until the order is repaired")

	e.unmisorder(t, id)

	require.Eventually(t, func() bool { return e.storedVersion(t, handler.Name()) == before+1 },
		patience, 20*time.Millisecond, "and done once it is")

	require.ErrorIs(t, stop(), context.Canceled)
}
