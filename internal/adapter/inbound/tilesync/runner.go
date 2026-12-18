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

	// lock, when set, makes the runner a leader-only updater: see Leader.
	lock  outbound.ProjectorLock
	retry time.Duration
}

// LeaderLockName is the name of the lock that elects the instance which downloads the tiles.
const LeaderLockName = "tiles"

// DefaultLeaderRetry is how often an instance that is not the leader checks whether it can take over.
const DefaultLeaderRetry = time.Minute

// Leader makes the runner download only while it holds lock, which is shared by every replica
// that uses the same tile directory. The other replicas do not download or prune: they only call
// the AfterSync function every retry, to switch to the archive the leader has installed, and take
// over when the leader goes away. Use it when the directory is shared (a ReadWriteMany volume);
// with a directory per instance every instance has to download for itself.
func (r *Runner) Leader(lock outbound.ProjectorLock, retry time.Duration) *Runner {
	if retry <= 0 {
		retry = DefaultLeaderRetry
	}

	r.lock = lock
	r.retry = retry

	return r
}

// New returns a Runner that syncs every interval. The first run starts after a random delay
// of up to jitter, so many instances starting together do not hit swisstopo at the same moment.
func New(svc inbound.TileSyncService, interval, jitter time.Duration) *Runner {
	return &Runner{svc: svc, interval: interval, jitter: jitter, log: slog.Default().WithGroup("tilesync")}
}

// AfterSync sets a function that runs after every sync run (whatever its outcome). The server
// uses it to switch to a freshly downloaded archive right away.
func (r *Runner) AfterSync(f func(context.Context)) *Runner {
	r.after = f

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
func (r *Runner) lead(ctx context.Context) bool {
	for {
		r.runOnce(ctx)

		if !sleep(ctx, r.interval) {
			return false
		}

		if checker, ok := r.lock.(outbound.LockLivenessChecker); ok {
			if err := checker.CheckHeld(ctx); err != nil {
				r.log.WarnContext(ctx, "lost the tile leader lock, standing down",
					slog.String("error", err.Error()))

				return true
			}
		}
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
