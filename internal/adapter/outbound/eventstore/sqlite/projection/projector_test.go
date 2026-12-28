package projection_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sqstore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite/projection"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// recordingHandler is a Handler that records what the projector gives it.
type recordingHandler struct {
	mu       sync.Mutex
	name     string
	version  int
	halt     bool
	failOn   string // event type that fails
	attempts int
	applied  []string
	resets   int
	onReset  func()
	applyCh  chan string
}

func (h *recordingHandler) Name() string      { return h.name }
func (h *recordingHandler) Version() int      { return h.version }
func (h *recordingHandler) HaltOnError() bool { return h.halt }
func (h *recordingHandler) Handles(streamType, _ string) bool {
	return streamType == "Widget"
}

func (h *recordingHandler) Apply(_ context.Context, e eventsourcing.Event) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if e.EventType == h.failOn {
		h.attempts++

		return errors.New("boom")
	}

	h.applied = append(h.applied, e.EventType)

	if h.applyCh != nil {
		h.applyCh <- e.EventType
	}

	return nil
}

func (h *recordingHandler) Reset(context.Context) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.resets++
	h.applied = nil

	if h.onReset != nil {
		h.onReset()
	}

	return nil
}

func (h *recordingHandler) appliedEvents() []string {
	h.mu.Lock()
	defer h.mu.Unlock()

	return append([]string(nil), h.applied...)
}

// insertEvent appends one raw event of a Widget stream.
func insertEvent(t *testing.T, db *sql.DB, stream uuid.UUID, version int, eventType string) {
	t.Helper()

	now := sqlite.FormatTime(time.Now())
	_, err := db.ExecContext(t.Context(), `
		INSERT INTO eventsourcing_events
		  (stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at)
		VALUES ('Widget', ?, ?, ?, '{}', '{}', ?, ?)`,
		stream.String(), version, eventType, now, now)
	require.NoError(t, err)
}

func newProjector(
	t *testing.T, read, write *sql.DB, handlers []projection.Handler, opts ...projection.Option,
) (*projection.Projector, *sqstore.Notifier) {
	t.Helper()

	notifier := sqstore.NewNotifier()
	store := sqstore.NewEventStore(read, write, sqstore.WallClock{})

	return projection.NewProjector(read, write, store, notifier, handlers, opts...), notifier
}

func TestProjector_CatchUpAppliesEachEventOnce(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1}
	proj, _ := newProjector(t, read, write, []projection.Handler{h})

	stream := uuid.New()
	insertEvent(t, write, stream, 1, "A")
	insertEvent(t, write, stream, 2, "B")

	// An event of a stream the handler does not handle is skipped.
	_, err := write.ExecContext(t.Context(), `
		INSERT INTO eventsourcing_events
		  (stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at)
		VALUES ('Other', ?, 1, 'X', '{}', '{}', ?, ?)`,
		uuid.NewString(), sqlite.FormatTime(time.Now()), sqlite.FormatTime(time.Now()))
	require.NoError(t, err)

	require.NoError(t, proj.CatchUp(t.Context()))
	assert.Equal(t, []string{"A", "B"}, h.appliedEvents())

	require.NoError(t, proj.CatchUp(t.Context()), "a second pass has nothing left to do")
	assert.Equal(t, []string{"A", "B"}, h.appliedEvents(), "the checkpoint advanced past the applied events")

	insertEvent(t, write, stream, 3, "C")
	require.NoError(t, proj.CatchUp(t.Context()))
	assert.Equal(t, []string{"A", "B", "C"}, h.appliedEvents())
}

func TestProjector_FailingEventIsParkedAndTheRestContinues(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1, failOn: "BAD"}
	proj, _ := newProjector(t, read, write, []projection.Handler{h})

	stream := uuid.New()
	insertEvent(t, write, stream, 1, "A")
	insertEvent(t, write, stream, 2, "BAD")
	insertEvent(t, write, stream, 3, "C")

	require.NoError(t, proj.CatchUp(t.Context()), "a failing event of a tolerant handler does not stop the projection")
	assert.Equal(t, []string{"A", "C"}, h.appliedEvents())
	assert.Equal(t, 3, h.attempts, "an event is retried before it is parked")

	var (
		version  int
		message  string
		attempts int
	)

	require.NoError(t, write.QueryRowContext(t.Context(), `
		SELECT version, error, attempts FROM eventsourcing_projection_dead_letter
		WHERE projection = 'test.handler' AND stream_id = ?`, stream.String()).Scan(&version, &message, &attempts))
	assert.Equal(t, 2, version)
	assert.Equal(t, "boom", message)
	assert.Equal(t, 3, attempts)
}

func TestProjector_HaltingHandlerStopsCatchUp(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.access", version: 1, halt: true, failOn: "BAD"}
	proj, _ := newProjector(t, read, write, []projection.Handler{h})

	stream := uuid.New()
	insertEvent(t, write, stream, 1, "A")
	insertEvent(t, write, stream, 2, "BAD")
	insertEvent(t, write, stream, 3, "C")

	err := proj.CatchUp(t.Context())
	require.ErrorContains(t, err, "halted on event BAD")
	assert.Equal(t, []string{"A"}, h.appliedEvents(), "nothing after the failing event is applied")

	var parked int
	require.NoError(t, write.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM eventsourcing_projection_dead_letter`).Scan(&parked))
	assert.Zero(t, parked, "a halting handler does not park the event")
}

func TestProjector_VersionChangeRebuildsAndDowngradeIsRefused(t *testing.T) {
	read, write := openTestDB(t)
	stream := uuid.New()

	v1 := &recordingHandler{name: "test.handler", version: 1}
	proj, _ := newProjector(t, read, write, []projection.Handler{v1})

	insertEvent(t, write, stream, 1, "A")
	require.NoError(t, proj.CatchUp(t.Context()))
	require.Equal(t, 0, v1.resets, "a first start has nothing to reset")

	v2 := &recordingHandler{name: "test.handler", version: 2}
	proj, _ = newProjector(t, read, write, []projection.Handler{v2})
	require.NoError(t, proj.CatchUp(t.Context()))
	assert.Equal(t, 1, v2.resets, "a newer handler version resets the read model")
	assert.Equal(t, []string{"A"}, v2.appliedEvents(), "and replays every event")

	var stored int
	require.NoError(t, write.QueryRowContext(t.Context(),
		`SELECT version FROM eventsourcing_projection_checkpoint WHERE name = 'test.handler'`).Scan(&stored))
	assert.Equal(t, 2, stored)

	old := &recordingHandler{name: "test.handler", version: 1}
	proj, _ = newProjector(t, read, write, []projection.Handler{old})
	require.ErrorContains(t, proj.CatchUp(t.Context()), "ahead of this build")
	assert.Zero(t, old.resets, "a downgrade must not wipe the read model")
}

func TestProjector_ResetAllReplaysEverything(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1}
	proj, _ := newProjector(t, read, write, []projection.Handler{h})

	stream := uuid.New()
	insertEvent(t, write, stream, 1, "A")
	insertEvent(t, write, stream, 2, "B")
	require.NoError(t, proj.CatchUp(t.Context()))

	// Park a dead letter to see that a reset clears it.
	_, err := write.ExecContext(t.Context(), `
		INSERT INTO eventsourcing_projection_dead_letter
		  (projection, cursor, stream_type, stream_id, version, error, attempts, parked_at)
		VALUES ('test.handler', x'00', 'Widget', ?, 9, 'old', 3, ?)`,
		stream.String(), sqlite.FormatTime(time.Now()))
	require.NoError(t, err)

	require.NoError(t, proj.ResetAll(t.Context()))
	assert.Equal(t, 1, h.resets)
	assert.Equal(t, []string{"A", "B"}, h.appliedEvents())

	var parked int
	require.NoError(t, write.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM eventsourcing_projection_dead_letter`).Scan(&parked))
	assert.Zero(t, parked, "a reset forgets the dead letters of the handler")
}

// While a handler's tables are emptied, Applied must not accept the cursor it had before: an import
// waiting for the projection would otherwise report done with its data missing.
func TestProjector_ResetClearsTheCheckpointBeforeTheTables(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1}
	proj, _ := newProjector(t, read, write, []projection.Handler{h})

	insertEvent(t, write, uuid.New(), 1, "A")
	require.NoError(t, proj.CatchUp(t.Context()))

	var cursorDuringReset []byte

	h.onReset = func() {
		_ = write.QueryRowContext(
			t.Context(),
			`SELECT cursor FROM eventsourcing_projection_checkpoint WHERE name = 'test.handler'`,
		).Scan(&cursorDuringReset)
	}

	require.NoError(t, proj.ResetAll(t.Context()))
	assert.Empty(t, cursorDuringReset, "the checkpoint is already cleared when the tables are emptied")
}

func TestProjector_ApplySingleUnknownHandler(t *testing.T) {
	read, write := openTestDB(t)
	proj, _ := newProjector(t, read, write, nil)

	err := proj.ApplySingle(t.Context(), "nope", eventsourcing.Event{})
	require.ErrorContains(t, err, `no handler named "nope"`)
}

func TestProjector_RunProjectsOnNotificationAndStopsOnCancel(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1, applyCh: make(chan string, 8)}

	retentionCalls := make(chan struct{}, 4)

	proj, notifier := newProjector(t, read, write, []projection.Handler{h},
		projection.WithRetention(func(context.Context) (bool, error) {
			retentionCalls <- struct{}{}

			return false, nil
		}))

	stream := uuid.New()
	insertEvent(t, write, stream, 1, "A")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- proj.Run(ctx) }()

	waitFor := func(want string) {
		t.Helper()

		select {
		case got := <-h.applyCh:
			assert.Equal(t, want, got)
		case <-time.After(10 * time.Second):
			require.FailNow(t, "projection did not apply "+want)
		}
	}

	waitFor("A") // the initial catch-up

	select {
	case <-retentionCalls:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "retention did not run after the first catch-up")
	}

	insertEvent(t, write, stream, 2, "B")
	require.NoError(t, notifier.Notify(ctx))
	waitFor("B") // a notification triggers the next pass

	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(10 * time.Second):
		require.FailNow(t, "Run did not stop after cancel")
	}

	assert.Empty(t, retentionCalls, "retention runs once, not after every pass")
}

func TestProjector_RetentionArchivingRebuildsTheReadModels(t *testing.T) {
	read, write := openTestDB(t)
	h := &recordingHandler{name: "test.handler", version: 1, applyCh: make(chan string, 8)}

	retention := func(context.Context) (bool, error) { return true, errors.New("partial failure") }
	proj, _ := newProjector(t, read, write, []projection.Handler{h}, projection.WithRetention(retention))

	insertEvent(t, write, uuid.New(), 1, "A")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- proj.Run(ctx) }()

	// The first catch-up applies A; archiving then resets the handler and replays A.
	for range 2 {
		select {
		case got := <-h.applyCh:
			assert.Equal(t, "A", got)
		case <-time.After(10 * time.Second):
			require.FailNow(t, "the read model was not rebuilt after archiving")
		}
	}

	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
	assert.Equal(t, 1, h.resets)
}

func TestProjector_RunFailsWhenProjectionIsAheadOfBuild(t *testing.T) {
	read, write := openTestDB(t)

	_, err := write.ExecContext(t.Context(),
		`INSERT INTO eventsourcing_projection_checkpoint (name, version, cursor) VALUES ('test.handler', 9, NULL)`)
	require.NoError(t, err)

	proj, _ := newProjector(t, read, write, []projection.Handler{&recordingHandler{name: "test.handler", version: 1}})
	require.ErrorContains(t, proj.Run(t.Context()), "init checkpoints")
}

// hookedStore calls onRead before every read of the event stream, so a test can look at the read
// models while the projector is in the middle of a rebuild.
type hookedStore struct {
	*sqstore.EventStore
	onRead func() error
}

func (s hookedStore) Read(
	ctx context.Context, after outbound.Cursor, limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	if err := s.onRead(); err != nil {
		return nil, nil, err
	}

	return s.EventStore.Read(ctx, after, limit)
}

// insertRawEvent appends one event of any stream with the given JSON payload.
func insertRawEvent(
	t *testing.T,
	db *sql.DB,
	streamType string,
	stream uuid.UUID,
	version int,
	eventType, data string,
) {
	t.Helper()

	now := sqlite.FormatTime(time.Now())
	_, err := db.ExecContext(t.Context(), `
		INSERT INTO eventsourcing_events
		  (stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at)
		VALUES (?, ?, ?, ?, ?, '{}', ?, ?)`,
		streamType, stream.String(), version, eventType, data, now, now)
	require.NoError(t, err)
}

// accessHistory appends the history of one incident that was open with an owner and was restricted later,
// with enough other events in between that the projector reads it in two batches.
func accessHistory(t *testing.T, db *sql.DB) uuid.UUID {
	t.Helper()

	incident := uuid.New()

	insertRawEvent(t, db, "IncidentAccess", incident, 1, "AccessInitialized",
		`{"mode":"open_operational","ownerSub":"owner-1"}`)

	for range 100 {
		insertEvent(t, db, uuid.New(), 1, "Filler")
	}

	insertRawEvent(t, db, "IncidentAccess", incident, 2, "AccessModeChanged", `{"mode":"restricted"}`)

	return incident
}

func accessMode(t *testing.T, db *sql.DB, incident uuid.UUID) string {
	t.Helper()

	var mode string

	err := db.QueryRowContext(t.Context(),
		`SELECT mode FROM readmodel_incident_access_mode WHERE incident_id = ?`, incident.String()).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) {
		return "none"
	}

	require.NoError(t, err)

	return mode
}

func storedVersion(t *testing.T, db *sql.DB, handler string) int {
	t.Helper()

	var version int

	require.NoError(t, db.QueryRowContext(t.Context(),
		`SELECT version FROM eventsourcing_projection_checkpoint WHERE name = ?`, handler).Scan(&version))

	return version
}

// A rebuild of the access read model must not be seen half done: while it replays, the incident below is
// open with an owner (anyone may manage it), a state that was replaced long before the end of its history.
func TestProjector_AccessRebuildIsNotVisibleToReaders(t *testing.T) {
	read, write := openTestDB(t)
	incident := accessHistory(t, write)
	checker := sqstore.NewIncidentAccessChecker(read)

	var (
		watching bool
		seen     []string
	)

	store := hookedStore{EventStore: sqstore.NewEventStore(read, write, sqstore.WallClock{})}
	store.onRead = func() error {
		if !watching {
			return nil
		}

		allowed, err := checker.Can(t.Context(), "mallory", shared.IncidentID(incident), access.IncidentManageAccess)
		require.NoError(t, err)
		assert.False(t, allowed, "a caller without a grant must never be allowed to manage a restricted incident")

		seen = append(seen, accessMode(t, read, incident))

		return nil
	}

	handler := projection.NewAccessHandler(write)
	proj := projection.NewProjector(read, write, store, sqstore.NewNotifier(), []projection.Handler{handler})

	// A first start projects the history in place, as it always did.
	require.NoError(t, proj.CatchUp(t.Context()))
	require.Equal(t, "restricted", accessMode(t, read, incident))

	// The next build has a newer handler version: the read model is rebuilt from the events.
	_, err := write.ExecContext(t.Context(),
		`UPDATE eventsourcing_projection_checkpoint SET version = ? WHERE name = ?`,
		handler.Version()-1, handler.Name())
	require.NoError(t, err)

	watching = true

	require.NoError(t, proj.CatchUp(t.Context()))

	require.GreaterOrEqual(t, len(seen), 3, "the rebuild reads the history in two batches and one that ends it")
	assert.Equal(t, []string{"restricted"}, slices.Compact(seen),
		"readers see the model as it was until the rebuild commits, never an earlier state of the history")
	assert.Equal(t, "restricted", accessMode(t, read, incident))
	assert.Equal(t, handler.Version(), storedVersion(t, write, handler.Name()))

	allowed, err := checker.Can(t.Context(), "owner-1", shared.IncidentID(incident), access.IncidentManageAccess)
	require.NoError(t, err)
	assert.True(t, allowed, "the rebuilt policies carry the owner's grant")
}

// A rebuild that fails leaves the read model, the checkpoint and the stored version as they were.
func TestProjector_FailedAccessRebuildKeepsTheReadModel(t *testing.T) {
	read, write := openTestDB(t)
	incident := accessHistory(t, write)

	handler := projection.NewAccessHandler(write)
	proj, _ := newProjector(t, read, write, []projection.Handler{handler})

	require.NoError(t, proj.CatchUp(t.Context()))

	_, err := write.ExecContext(t.Context(),
		`UPDATE eventsourcing_projection_checkpoint SET version = ? WHERE name = ?`,
		handler.Version()-1, handler.Name())
	require.NoError(t, err)

	// An event the handler cannot apply, after everything else.
	insertRawEvent(t, write, "AccessGroup", uuid.New(), 1, "GroupCreated", `{"name":1}`)

	require.ErrorContains(t, proj.CatchUp(t.Context()), "projection readmodel.access halted on event GroupCreated")

	assert.Equal(t, "restricted", accessMode(t, read, incident), "the read model is not left empty or half built")
	assert.Equal(t, handler.Version()-1, storedVersion(t, write, handler.Name()),
		"the old version makes the next start rebuild again")
}

func TestProjector_AccessRebuildOfAnEmptyStore(t *testing.T) {
	read, write := openTestDB(t)
	handler := projection.NewAccessHandler(write)
	proj, _ := newProjector(t, read, write, []projection.Handler{handler})

	_, err := write.ExecContext(t.Context(),
		`INSERT INTO eventsourcing_projection_checkpoint (name, version, cursor) VALUES (?, ?, NULL)`,
		handler.Name(), handler.Version()-1)
	require.NoError(t, err)

	require.NoError(t, proj.CatchUp(t.Context()))
	assert.Equal(t, handler.Version(), storedVersion(t, write, handler.Name()))
}

func rebuildRequired(t *testing.T, db *sql.DB, handler string) bool {
	t.Helper()

	var required bool

	require.NoError(t, db.QueryRowContext(t.Context(),
		`SELECT rebuild_required FROM eventsourcing_projection_checkpoint WHERE name = ?`, handler).Scan(&required))

	return required
}

// Retention archives incidents and the rebuild after it fails. The handler version did not change, so the
// failed rebuild leaves the old version and cursor behind: the flag stored before the archive is what makes the
// next start rebuild, and the rebuild that succeeds clears it.
func TestProjector_FailedRebuildAfterRetentionIsRepeatedOnRestart(t *testing.T) {
	read, write := openTestDB(t)
	incident := accessHistory(t, write)

	handler := projection.NewAccessHandler(write)
	badEvent := uuid.New()
	archived := make(chan struct{})

	inserted := make(chan struct{})

	retention := func(context.Context) (bool, error) {
		close(archived)
		<-inserted // the archive has run; the test appends what the rebuild cannot apply

		return true, nil
	}

	proj, _ := newProjector(t, read, write, []projection.Handler{handler}, projection.WithRetention(retention))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- proj.Run(ctx) }()

	select {
	case <-archived:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "retention did not run")
	}

	insertRawEvent(t, write, "AccessGroup", badEvent, 1, "GroupCreated", `{"name":1}`)
	close(inserted)

	// The rebuild after the archive fails (or is cancelled); either way the flag stays.
	require.Eventually(
		t,
		func() bool { return rebuildRequired(t, read, handler.Name()) },
		10*time.Second,
		10*time.Millisecond,
	)
	time.Sleep(200 * time.Millisecond)
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)

	assert.True(t, rebuildRequired(t, read, handler.Name()), "the failed rebuild leaves the obligation")
	assert.Equal(
		t,
		handler.Version(),
		storedVersion(t, write, handler.Name()),
		"the version alone would skip the rebuild",
	)

	// The next start, with the cause gone, rebuilds although the version is current.
	_, err := write.ExecContext(t.Context(), `DELETE FROM eventsourcing_events WHERE stream_id = ?`, badEvent.String())
	require.NoError(t, err)

	// Stands for the stale row of an archived incident: only a rebuild takes it away.
	_, err = write.ExecContext(t.Context(),
		`UPDATE readmodel_incident_access_mode SET mode = 'open' WHERE incident_id = ?`, incident.String())
	require.NoError(t, err)

	restarted, _ := newProjector(t, read, write, []projection.Handler{projection.NewAccessHandler(write)})
	require.NoError(t, restarted.CatchUp(t.Context()))

	assert.False(t, rebuildRequired(t, read, handler.Name()), "the rebuild that succeeds clears the flag")
	assert.Equal(t, "restricted", accessMode(t, read, incident), "and the read model is the replayed history")
}

// A retention pass that archives nothing clears the flags it set itself, not one that an earlier pass left
// behind with a rebuild that failed. Without a restart in between, the later pass must neither clear the flag
// nor archive over the pending rebuild.
func TestProjector_NoOpRetentionDoesNotClearPendingRebuild(t *testing.T) {
	read, write := openTestDB(t)
	incident := accessHistory(t, write)

	handler := projection.NewAccessHandler(write)
	badEvent := uuid.New()
	archived := make(chan struct{})
	inserted := make(chan struct{})

	var calls atomic.Int32

	retention := func(context.Context) (bool, error) {
		if calls.Add(1) > 1 {
			return false, nil // every later pass finds nothing to archive
		}

		close(archived)
		<-inserted // the archive has run; the test appends what the rebuild cannot apply

		return true, nil
	}

	proj, _ := newProjector(t, read, write, []projection.Handler{handler}, projection.WithRetention(retention))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- proj.Run(ctx) }()

	select {
	case <-archived:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "retention did not run")
	}

	insertRawEvent(t, write, "AccessGroup", badEvent, 1, "GroupCreated", `{"name":1}`)
	close(inserted)

	require.Eventually(
		t,
		func() bool { return rebuildRequired(t, read, handler.Name()) },
		10*time.Second,
		10*time.Millisecond,
	)
	time.Sleep(200 * time.Millisecond)
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
	require.True(t, rebuildRequired(t, read, handler.Name()))

	// The next retention pass, same process: the rebuild still fails, so retention waits and the flag stands.
	require.Error(t, proj.RunRetentionOnce(t.Context()))
	assert.EqualValues(t, 1, calls.Load(), "retention does not run over a pending rebuild")
	assert.True(t, rebuildRequired(t, read, handler.Name()), "a pass that did not set the flag does not clear it")

	// The restart, with the cause gone, rebuilds although the version is current.
	_, err := write.ExecContext(t.Context(), `DELETE FROM eventsourcing_events WHERE stream_id = ?`, badEvent.String())
	require.NoError(t, err)

	_, err = write.ExecContext(t.Context(),
		`UPDATE readmodel_incident_access_mode SET mode = 'open' WHERE incident_id = ?`, incident.String())
	require.NoError(t, err)

	restarted, _ := newProjector(t, read, write, []projection.Handler{projection.NewAccessHandler(write)})
	require.NoError(t, restarted.CatchUp(t.Context()))

	assert.False(t, rebuildRequired(t, read, handler.Name()))
	assert.Equal(t, "restricted", accessMode(t, read, incident))
}
