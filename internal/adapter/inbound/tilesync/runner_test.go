package tilesync

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	"github.com/f-eld-ch/sitrep/internal/core/domain/maptile"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

type fakeSvc struct {
	syncs, prunes atomic.Int32
	syncErr       error
	report        inbound.SyncReport
}

func (f *fakeSvc) Sync(context.Context) (inbound.SyncReport, error) {
	f.syncs.Add(1)

	return f.report, f.syncErr
}

func (f *fakeSvc) Status(context.Context) ([]inbound.TilesetStatus, error) { return nil, nil }

func (f *fakeSvc) Prune(context.Context) ([]inbound.PrunedFile, error) {
	f.prunes.Add(1)

	return nil, nil
}

func runFor(t *testing.T, svc inbound.TileSyncService, interval, jitter, d time.Duration) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), d)
	defer cancel()

	done := make(chan struct{})

	go func() {
		New(svc, WithInterval(interval), WithJitter(jitter)).Run(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.Fail(t, "Run did not stop when the context ended")
	}
}

func TestRunner_SyncsAtStartAndOnEveryTick(t *testing.T) {
	svc := &fakeSvc{}

	runFor(t, svc, 20*time.Millisecond, 0, 150*time.Millisecond)

	assert.GreaterOrEqual(t, svc.syncs.Load(), int32(3), "once at start, then every interval")
	assert.Equal(t, svc.syncs.Load(), svc.prunes.Load(), "every run cleans up first")
}

func TestRunner_StopsDuringStartupDelay(t *testing.T) {
	svc := &fakeSvc{}

	runFor(t, svc, time.Hour, time.Hour, 50*time.Millisecond)

	assert.Zero(t, svc.syncs.Load(), "cancelled before the first run")
}

func TestRunner_KeepsGoingAfterFailures(t *testing.T) {
	svc := &fakeSvc{syncErr: errors.New("boom")}

	runFor(t, svc, 20*time.Millisecond, 0, 100*time.Millisecond)

	assert.GreaterOrEqual(t, svc.syncs.Load(), int32(2))
}

func TestRunner_SurvivesAFailedTileset(t *testing.T) {
	svc := &fakeSvc{report: inbound.SyncReport{Tilesets: []inbound.TilesetSync{
		{Tileset: maptile.Supported[0], Outcome: inbound.SyncFailed, Err: errors.New("offline")},
	}}}

	runFor(t, svc, 20*time.Millisecond, 0, 80*time.Millisecond)

	assert.GreaterOrEqual(t, svc.syncs.Load(), int32(2))
}

func TestRunner_SkipsWhenASyncIsAlreadyRunning(t *testing.T) {
	svc := &fakeSvc{syncErr: inbound.ErrSyncInProgress}

	runFor(t, svc, 20*time.Millisecond, 0, 80*time.Millisecond)

	assert.GreaterOrEqual(t, svc.syncs.Load(), int32(2))
}

func TestRunner_CallsAfterSyncAfterEveryRun(t *testing.T) {
	svc := &fakeSvc{syncErr: errors.New("boom")} // also after a failed run

	var after atomic.Int32

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	New(svc, WithInterval(20*time.Millisecond), WithAfterSync(func(context.Context) { after.Add(1) })).Run(ctx)

	assert.Equal(t, svc.syncs.Load(), after.Load(), "once per run, whatever its outcome")
	assert.GreaterOrEqual(t, after.Load(), int32(2))
}

// lockSet is a lock shared by several runners, like the advisory lock on the database.
type lockSet struct{ inner *inmem.ProjectorLock }

func (l lockSet) Acquire(ctx context.Context, name string) (func(), error) {
	return l.inner.Acquire(ctx, name)
}

func runLeaderCandidates(
	t *testing.T,
	lock outbound.ProjectorLock,
	svcs []*fakeSvc,
	afters []*atomic.Int32,
	d time.Duration,
) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), d)
	defer cancel()

	done := make(chan struct{}, len(svcs))

	for i, svc := range svcs {
		go func() {
			New(svc,
				WithInterval(20*time.Millisecond),
				WithAfterSync(func(context.Context) { afters[i].Add(1) }),
				WithLeader(lock, 10*time.Millisecond),
			).Run(ctx)

			done <- struct{}{}
		}()
	}

	for range svcs {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			require.Fail(t, "Run did not stop when the context ended")
		}
	}
}

func TestRunner_LeaderOnlyOneInstanceDownloads(t *testing.T) {
	lock := lockSet{inner: inmem.NewProjectorLock()}
	svcs := []*fakeSvc{{}, {}, {}}
	afters := []*atomic.Int32{{}, {}, {}}

	runLeaderCandidates(t, lock, svcs, afters, 200*time.Millisecond)

	leaders := 0

	for i, svc := range svcs {
		if svc.syncs.Load() > 0 {
			leaders++

			assert.Positive(t, svc.prunes.Load(), "the leader prunes")
		} else {
			assert.Zero(t, svc.prunes.Load(), "a follower does not prune")
			assert.Positive(t, afters[i].Load(), "a follower still refreshes to see the leader's archive")
		}
	}

	assert.Equal(t, 1, leaders, "exactly one instance downloads")
}

func TestRunner_LeaderIsReleasedWhenItStops(t *testing.T) {
	lock := lockSet{inner: inmem.NewProjectorLock()}

	runLeaderCandidates(t, lock, []*fakeSvc{{}}, []*atomic.Int32{{}}, 100*time.Millisecond)

	release, err := lock.Acquire(t.Context(), LeaderLockName)
	require.NoError(t, err, "the lock is free after the leader stopped")
	release()
}

func TestRunner_FollowerTakesOverWhenTheLeaderGoesAway(t *testing.T) {
	lock := lockSet{inner: inmem.NewProjectorLock()}

	release, err := lock.Acquire(t.Context(), LeaderLockName)
	require.NoError(t, err)

	svc := &fakeSvc{}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)

	defer cancel()

	go New(svc, WithInterval(20*time.Millisecond), WithLeader(lock, 10*time.Millisecond)).Run(ctx)

	time.Sleep(100 * time.Millisecond)
	assert.Zero(t, svc.syncs.Load(), "no download while another instance leads")

	release()

	assert.Eventually(t, func() bool { return svc.syncs.Load() > 0 }, time.Second, 10*time.Millisecond)
}

// checkedLock is a lock that can be made to report that it was lost, like a dropped database session.
type checkedLock struct {
	lockSet
	lost atomic.Bool
}

func (l *checkedLock) CheckHeld(context.Context) error {
	if l.lost.Load() {
		return errors.New("session reset")
	}

	return nil
}

// blockingSvc downloads until its context ends, like a long download.
type blockingSvc struct {
	fakeSvc
	started chan struct{}
	stopped chan struct{}
}

func (b *blockingSvc) Sync(ctx context.Context) (inbound.SyncReport, error) {
	b.syncs.Add(1)

	select {
	case b.started <- struct{}{}:
	default:
	}

	<-ctx.Done()

	select {
	case b.stopped <- struct{}{}:
	default:
	}

	return inbound.SyncReport{}, ctx.Err()
}

func TestRunner_LosingTheLockStopsTheRunningDownload(t *testing.T) {
	lock := &checkedLock{lockSet{inner: inmem.NewProjectorLock()}, atomic.Bool{}}
	svc := &blockingSvc{started: make(chan struct{}, 1), stopped: make(chan struct{}, 1)}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan struct{})

	go func() {
		// The interval is long: only the lock watch can notice the loss while the download runs.
		New(svc, WithInterval(time.Hour), WithLeader(lock, 10*time.Millisecond)).Run(ctx)
		close(done)
	}()

	select {
	case <-svc.started:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the leader did not start downloading")
	}

	lock.lost.Store(true)

	select {
	case <-svc.stopped:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the download kept running after the lock was lost")
	}

	// The lock is let go before the instance competes again.
	lock.lost.Store(false)

	assert.Eventually(t, func() bool { return svc.syncs.Load() >= 2 }, 5*time.Second, 10*time.Millisecond,
		"the instance competes again and, as the only candidate, leads again")

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.Fail(t, "Run did not stop when the context ended")
	}
}
