// Package tilesync is the driving adapter that keeps the local tile archives up to date:
// it calls TileSyncService on start and then at a fixed interval, like the projector's
// background loops. It is only started when map.tiles.auto-download is enabled.
package tilesync

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// Runner runs TileSyncService periodically.
type Runner struct {
	svc      inbound.TileSyncService
	interval time.Duration
	jitter   time.Duration
	log      *slog.Logger
	after    func(context.Context)

	// lock, when set, makes the runner a leader-only updater: see WithLeader.
	lock  outbound.ProjectorLock
	retry time.Duration
}

// LeaderLockName is the name of the lock that elects the instance which downloads the tiles.
const LeaderLockName = "tiles"

// DefaultLeaderRetry is how often an instance that is not the leader checks whether it can take over.
const DefaultLeaderRetry = time.Minute

// DefaultInterval is how often the runner syncs unless WithInterval says otherwise.
const DefaultInterval = 24 * time.Hour

// Option configures a Runner.
type Option func(*Runner)

// WithInterval sets how often the runner syncs (default DefaultInterval).
func WithInterval(d time.Duration) Option {
	return func(r *Runner) { r.interval = d }
}

// WithJitter delays the first run by a random time of up to d, so many instances starting
// together do not hit swisstopo at the same moment (default: no delay).
func WithJitter(d time.Duration) Option {
	return func(r *Runner) { r.jitter = d }
}

// WithAfterSync sets a function that runs after every sync run (whatever its outcome). The server
// uses it to switch to a freshly downloaded archive right away.
func WithAfterSync(f func(context.Context)) Option {
	return func(r *Runner) { r.after = f }
}

// WithLeader makes the runner download only while it holds lock, which is shared by every replica
// that uses the same tile directory. The other replicas do not download or prune: they only call
// the WithAfterSync function every retry, to switch to the archive the leader has installed, and take
// over when the leader goes away. Use it when the directory is shared (a ReadWriteMany volume);
// with a directory per instance every instance has to download for itself.
func WithLeader(lock outbound.ProjectorLock, retry time.Duration) Option {
	if retry <= 0 {
		retry = DefaultLeaderRetry
	}

	return func(r *Runner) {
		r.lock = lock
		r.retry = retry
	}
}

// New returns a Runner for svc that syncs once at start and then every interval.
func New(svc inbound.TileSyncService, opts ...Option) *Runner {
	r := &Runner{svc: svc, interval: DefaultInterval, log: slog.Default().WithGroup("tilesync")}

	for _, o := range opts {
		o(r)
	}

	return r
}

// Run blocks until ctx is cancelled.
func (r *Runner) Run(ctx context.Context) {
	r.log.InfoContext(ctx, "tile updater started", slog.Duration("interval", r.interval))

	if r.jitter > 0 {
		if !sleep(ctx, rand.N(r.jitter)) { //nolint:gosec // spreading load, not security
			return
		}
	}

	if r.lock != nil {
		r.runAsCandidate(ctx)

		return
	}

	for {
		r.runOnce(ctx)

		if !sleep(ctx, r.interval) {
			r.log.InfoContext(context.WithoutCancel(ctx), "tile updater stopped")

			return
		}
	}
}

// runAsCandidate competes for the leader lock. The leader syncs every interval and keeps the
// lock between runs; a follower looks again every retry.
func (r *Runner) runAsCandidate(ctx context.Context) {
	defer r.log.InfoContext(context.WithoutCancel(ctx), "tile updater stopped")

	for {
		release, err := r.lock.Acquire(ctx, LeaderLockName)

		switch {
		case err == nil:
			r.log.InfoContext(ctx, "this instance downloads the map tiles")

			if !r.lead(ctx) {
				release()

				return
			}

			release()
		case errors.Is(err, outbound.ErrLockHeld):
			r.log.DebugContext(ctx, "another instance downloads the map tiles")
		case errors.Is(err, context.Canceled):
			return
		default:
			r.log.WarnContext(ctx, "tile leader election failed", slog.String("error", err.Error()))
		}

		// Not the leader: the leader may have installed something new.
		if r.after != nil {
			r.after(ctx)
		}

		if !sleep(ctx, r.retry) {
			return
		}
	}
}

// lead syncs while the lock is held. It returns true when the lock was lost and the instance
// should compete again, false when ctx ended.
//
// The lock is watched every retry for as long as the instance leads, also while a download is
// running: on loss the active sync is cancelled and waited for before the next election, so a
// new leader never writes next to the old one.
func (r *Runner) lead(ctx context.Context) bool {
	leadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	lost := make(chan struct{})

	var wg sync.WaitGroup

	if checker, ok := r.lock.(outbound.LockLivenessChecker); ok {
		wg.Go(func() { r.watchLock(leadCtx, checker, cancel, lost) })
	}

	defer wg.Wait()

	for {
		r.runOnce(leadCtx)

		if !sleep(leadCtx, r.interval) {
			select {
			case <-lost:
				return true
			default:
				return false
			}
		}
	}
}

// watchLock checks every retry that the lock is still held. When it is not, it closes lost and
// cancels the leader's context, which stops the running sync.
func (r *Runner) watchLock(
	ctx context.Context,
	checker outbound.LockLivenessChecker,
	cancel context.CancelFunc,
	lost chan<- struct{},
) {
	for sleep(ctx, r.retry) {
		err := checker.CheckHeld(ctx)
		if err == nil || ctx.Err() != nil {
			continue
		}

		r.log.WarnContext(ctx, "lost the tile leader lock, standing down", slog.String("error", err.Error()))

		close(lost)
		cancel()

		return
	}
}

func (r *Runner) runOnce(ctx context.Context) {
	// Remove leftovers first so a full disk does not block the download.
	if _, err := r.svc.Prune(ctx); err != nil && !errors.Is(err, context.Canceled) {
		r.log.WarnContext(ctx, "tile cleanup failed", slog.String("error", err.Error()))
	}

	report, err := r.svc.Sync(ctx)

	if r.after != nil {
		defer r.after(ctx)
	}

	switch {
	case errors.Is(err, inbound.ErrSyncInProgress):
		r.log.DebugContext(ctx, "tile sync already running, skipping")
	case err != nil:
		if !errors.Is(err, context.Canceled) {
			r.log.WarnContext(ctx, "tile sync failed", slog.String("error", err.Error()))
		}
	default:
		r.logSummary(ctx, report)

		for _, ts := range report.Tilesets {
			if ts.Outcome == inbound.SyncFailed || ts.Outcome == inbound.SyncSkippedDiskSpace {
				r.log.WarnContext(ctx, "tileset not updated, will retry",
					slog.String("tileset", ts.Tileset.String()),
					slog.String("outcome", string(ts.Outcome)),
					slog.String("error", errorText(ts.Err)))
			}
		}
	}
}

// errorText is err's message; a tileset outcome that should carry an error but does not is
// reported as unknown instead of crashing the updater.
func errorText(err error) string {
	if err == nil {
		return "unknown"
	}

	return err.Error()
}

// sleep waits for d or until ctx is cancelled; it reports whether the full time passed.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// logSummary logs one line per run, so a quiet "up to date" run is still visible.
func (r *Runner) logSummary(ctx context.Context, report inbound.SyncReport) {
	parts := make([]string, 0, len(report.Tilesets))
	for _, ts := range report.Tilesets {
		parts = append(parts, ts.Tileset.Name+"="+string(ts.Outcome))
	}

	r.log.InfoContext(ctx, "tile sync finished",
		slog.String("result", strings.Join(parts, " ")),
		slog.Duration("next_check_in", r.interval))
}
