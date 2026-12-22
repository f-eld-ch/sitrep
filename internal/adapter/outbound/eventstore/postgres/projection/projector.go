// Package projection contains the projection handlers and the projector loop.
//
// Each handler applies one event to one read-model table. The projector loop
// reads the global event stream from the checkpoint, applies handlers in
// registration order, and advances the checkpoint.
//
// All projections are asynchronous — they run outside the write transaction.
// NOTIFY wakes the projector on commit; a persistent LISTEN connection avoids
// missing notifications between catch-up passes.
package projection

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// DefaultLockName is the stable advisory-lock key used by NewProjector. It
// covers all handlers in a single projector instance.
//
// STABILITY CONTRACT: changing this value causes two replica builds to use
// different lock names and both win the election simultaneously. It is pinned
// by TestDefaultLockName in the test suite.
const DefaultLockName = "postgres-projector"

const (
	defaultStandbyInterval        = 5 * time.Second
	maxConsecutiveCatchUpFailures = 5
)

// errProjectionAhead is returned by initCheckpoints when a stored handler
// version is newer than the current build, indicating this replica is running
// older code during a rolling deploy. The caller should yield the lock.
var errProjectionAhead = errors.New("stored projection version is ahead of this build")

// errCatchUpStuck is returned by lead when catch-up fails consecutively more
// than maxConsecutiveCatchUpFailures times, so the leader releases and a
// standby can try.
var errCatchUpStuck = errors.New("projector: too many consecutive catch-up failures")

func recordSpanError(span trace.Span, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}

// Option configures a Projector.
type Option func(*Projector)

// WithRetention runs maintenance only from the elected projector leader. The
// callback returns true when it removed live event streams and requires a full
// read-model rebuild.
func WithRetention(run func(context.Context) (bool, error)) Option {
	return func(p *Projector) { p.runRetention = run }
}

// WithLock sets the leader-election lock. Without this option a no-op lock is
// used, which means all replicas project concurrently (the pre-lock behaviour).
func WithLock(l outbound.ProjectorLock) Option {
	return func(p *Projector) { p.lock = l }
}

// WithLockName overrides the lock name passed to Acquire (default: DefaultLockName).
// Changing the name between builds causes two builds to use different keys and
// both win the election — only change this in tests.
func WithLockName(name string) Option {
	return func(p *Projector) { p.lockName = name }
}

// WithStandbyInterval overrides the sleep between election retries on standbys
// and after stepping down (default: 5 s). Set to a shorter value in tests.
func WithStandbyInterval(d time.Duration) Option {
	return func(p *Projector) { p.standbyInterval = d }
}

// noopLock is the default lock when WithLock is not provided. It always
// succeeds, preserving the pre-election single-replica behaviour.
type noopLock struct{}

func (noopLock) Acquire(_ context.Context, _ string) (func(), error) { return func() {}, nil }

type listenStarter interface {
	EnsureListening(context.Context) error
}

// Compile-time assertion: Projector satisfies the outbound.Projector port.
var _ outbound.Projector = (*Projector)(nil)

// Handler applies a single event to a read-model table.
type Handler interface {
	// Name is the stable identifier stored in projection_checkpoint.
	Name() string
	// Version is bumped whenever the handler's schema or logic changes,
	// triggering a full rebuild on next startup.
	Version() int
	// Handles returns true if the handler is interested in this stream/event type pair.
	Handles(streamType, eventType string) bool
	// Apply writes the event to the read model. Must be idempotent.
	Apply(ctx context.Context, e eventsourcing.Event) error
	// Reset truncates all read-model tables owned by this handler.
	// Called automatically when Version() changes between restarts.
	Reset(ctx context.Context) error
}

type haltOnErrorHandler interface {
	HaltOnError() bool
}

// atomicRebuilder is implemented by handlers whose read model decides what a caller may see or do. Emptied
// and refilled in place, such a model passes through every state of its history on its way to the present (a
// restricted incident is open again, a revoked grant is active again) while requests are already authorized
// against it. The projector rebuilds these handlers in one transaction instead, see rebuildAtomically, and
// hands Reset and Apply a context that carries it (pgxTxFromCtx) and says so (rebuilding).
type atomicRebuilder interface {
	// FinishRebuild runs in the rebuild transaction after the last event was applied. Apply leaves what is
	// derived from the whole read model to it while rebuilding(ctx) is true: derived after every event, it
	// would take time quadratic in the number of events, inside a transaction that readers cannot see yet.
	FinishRebuild(ctx context.Context) error
}

// rebuildKeyType is the context key that marks the transaction of an atomic rebuild.
type rebuildKeyType struct{}

// rebuilding reports whether ctx belongs to the transaction of an atomic rebuild.
func rebuilding(ctx context.Context) bool {
	_, ok := ctx.Value(rebuildKeyType{}).(struct{})

	return ok
}

const batchSize = 100

// Projector reads the global event stream and applies handlers.
type Projector struct {
	pool     *pgxpool.Pool
	store    outbound.EventStore
	notifier outbound.EventNotifier
	handlers []Handler
	log      *slog.Logger
	tracer   trace.Tracer

	// leader election
	lock            outbound.ProjectorLock
	lockName        string
	standbyInterval time.Duration
	xidCheckEvery   time.Duration
	runRetention    func(context.Context) (bool, error)

	// metrics
	eventsApplied   metric.Int64Counter
	catchupDur      metric.Float64Histogram
	handlerErrors   metric.Int64Counter
	deadLetters     metric.Int64Counter
	leaderAcquired  metric.Int64Counter
	lockContended   metric.Int64Counter
	rebuildsRefused metric.Int64Counter

	// event order guard, see xidcheck.go. parked holds the handlers whose rebuild was refused;
	// only the leading goroutine touches it and the fields below it, except the atomics.
	parked       map[string]bool
	lastXIDCheck time.Time
	lastXIDLog   time.Time
	xidBroken    bool
	// xidReported is set once the first check of a leadership has been logged, healthy or not.
	xidReported bool
	// xidChecked is set after the first check, so the gauges report nothing before they know.
	xidChecked    atomic.Bool
	xidUnreadable atomic.Int64
	xidAhead      atomic.Int64
	xidMisordered atomic.Int64
	xidOffset     atomic.Int64
}

func NewProjector(
	pool *pgxpool.Pool,
	store outbound.EventStore,
	notifier outbound.EventNotifier,
	handlers []Handler,
	opts ...Option,
) *Projector {
	meter := otel.Meter("sitrep/projector")

	eventsApplied, _ := meter.Int64Counter("projector.events.applied",
		metric.WithDescription("Number of events successfully applied by each projection handler"),
		metric.WithUnit("{event}"),
	)
	catchupDur, _ := meter.Float64Histogram("projector.catchup.duration",
		metric.WithDescription("Duration of each catch-up pass"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5),
	)
	handlerErrors, _ := meter.Int64Counter("projector.errors",
		metric.WithDescription("Number of errors encountered during event application"),
		metric.WithUnit("{error}"),
	)
	deadLetters, _ := meter.Int64Counter("projector.dead_letters",
		metric.WithDescription("Number of events parked to the dead-letter table"),
		metric.WithUnit("{event}"),
	)
	leaderAcquired, _ := meter.Int64Counter("projector.leadership.acquired",
		metric.WithDescription("Number of times this instance has been elected projector leader"),
		metric.WithUnit("{election}"),
	)
	lockContended, _ := meter.Int64Counter("projector.lock.contended",
		metric.WithDescription("Number of times lock acquisition was skipped because another instance leads"),
		metric.WithUnit("{skip}"),
	)
	rebuildsRefused, _ := meter.Int64Counter(
		"projector.rebuilds.refused",
		metric.WithDescription(
			"Number of read-model rebuilds refused because the event store holds events the projector cannot read",
		),
		metric.WithUnit("{rebuild}"),
	)

	p := &Projector{
		pool:            pool,
		store:           store,
		notifier:        notifier,
		handlers:        handlers,
		log:             slog.Default().WithGroup("projector"),
		tracer:          otel.Tracer("sitrep/projector"),
		lock:            noopLock{},
		lockName:        DefaultLockName,
		standbyInterval: defaultStandbyInterval,
		xidCheckEvery:   xidCheckInterval,
		eventsApplied:   eventsApplied,
		catchupDur:      catchupDur,
		handlerErrors:   handlerErrors,
		deadLetters:     deadLetters,
		leaderAcquired:  leaderAcquired,
		lockContended:   lockContended,
		rebuildsRefused: rebuildsRefused,
	}
	for _, o := range opts {
		o(p)
	}

	p.registerXIDGauges(meter)

	return p
}

// Run drives leader election and, while elected, the projection loop. Only the
// elected instance touches the database; standbys idle. Run returns only when
// ctx is cancelled — transient acquisition and catch-up failures cause a
// step-down and re-election, not a permanent stop.
func (p *Projector) Run(ctx context.Context) error {
	names := make([]string, len(p.handlers))
	for i, h := range p.handlers {
		names[i] = h.Name()
	}

	p.log.InfoContext(ctx, "projector starting", slog.String("handlers", strings.Join(names, ",")))

	for {
		release, err := p.acquireLock(ctx)
		switch {
		case errors.Is(err, outbound.ErrLockHeld):
			p.lockContended.Add(ctx, 1)
			p.log.DebugContext(ctx, "another instance is leading, standing by")
		case err != nil:
			p.log.ErrorContext(ctx, "projector lock acquisition failed", slog.String("error", err.Error()))
		default:
			p.leaderAcquired.Add(ctx, 1)
			p.log.InfoContext(ctx, "projector elected leader", slog.String("lock", p.lockName))

			if leadErr := p.lead(ctx, release); leadErr != nil && !errors.Is(leadErr, context.Canceled) {
				p.log.WarnContext(ctx, "projector stepping down", slog.String("error", leadErr.Error()))
			}
		}

		if !p.sleep(ctx, p.standbyInterval) {
			p.log.InfoContext(ctx, "projector stopped")
			return ctx.Err()
		}
	}
}

func (p *Projector) acquireLock(ctx context.Context) (release func(), err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.AcquireLock",
		trace.WithAttributes(attribute.String("projector.lock_name", p.lockName)))

	defer func() {
		if err != nil && !errors.Is(err, outbound.ErrLockHeld) {
			recordSpanError(span, err)
		}

		span.End()
	}()

	return p.lock.Acquire(ctx, p.lockName)
}

// lead runs the projection loop while this instance holds the lock. It calls
// release (via defer) before returning, guaranteeing the lock is freed before
// pool.Close() in Teardown.
func (p *Projector) lead(ctx context.Context, release func()) error {
	defer release()

	// A standby reports nothing: the gauges belong to the leader.
	defer p.xidChecked.Store(false)

	// Every leadership starts with a check that is logged, whatever it finds, and with a clean slate.
	p.lastXIDCheck, p.lastXIDLog, p.xidReported, p.xidBroken = time.Time{}, time.Time{}, false, false

	// initCheckpoints runs on every election: a newly elected leader must
	// re-check handler versions, and the check is idempotent.
	if err := p.initCheckpoints(ctx); err != nil {
		if errors.Is(err, errProjectionAhead) {
			// This build is older than the stored projection; yield to the
			// newer replica instead of rebuilding read models backwards.
			p.log.ErrorContext(ctx, "this build is older than the stored projection, yielding leadership",
				slog.String("error", err.Error()))
		}

		return fmt.Errorf("projector: init checkpoints: %w", err)
	}

	if starter, ok := p.notifier.(listenStarter); ok {
		if err := starter.EnsureListening(ctx); err != nil {
			return fmt.Errorf("projector: start notifier listener: %w", err)
		}
	}

	retentionTicker := time.NewTicker(time.Hour)
	defer retentionTicker.Stop()

	consecutiveFailures := 0
	first := true

	for {
		if err := p.reviewXIDs(ctx); err != nil {
			return err
		}

		if err := p.catchUp(ctx); err != nil {
			if errors.Is(err, context.Canceled) {
				return ctx.Err()
			}

			consecutiveFailures++
			p.log.ErrorContext(ctx, "projector catch-up failed",
				slog.String("error", err.Error()),
				slog.Int("consecutive_failures", consecutiveFailures))

			if consecutiveFailures >= maxConsecutiveCatchUpFailures {
				return fmt.Errorf("%w after %d failures: %w", errCatchUpStuck, consecutiveFailures, err)
			}
		} else {
			consecutiveFailures = 0
		}

		if first {
			p.log.InfoContext(ctx, "projector ready — initial catch-up complete")

			if err := p.runRetentionOnce(ctx); err != nil {
				return err
			}

			first = false
		}

		// Check that the advisory lock is still held before the next cycle.
		// This guards against silent split-brain when the lock connection is dropped.
		if checker, ok := p.lock.(outbound.LockLivenessChecker); ok {
			if err := checker.CheckHeld(ctx); err != nil {
				return fmt.Errorf("projector: lock lost: %w", err)
			}
		}

		if err := p.waitForNotificationOrRetention(ctx, retentionTicker.C, p.recheckXIDs()); err != nil {
			return err
		}
	}
}

func (p *Projector) waitForNotificationOrRetention(
	ctx context.Context,
	retentionC, recheckC <-chan time.Time,
) error {
	waitCtx, cancel := context.WithCancel(ctx)

	waitDone := make(chan error, 1)
	go func() { waitDone <- p.notifier.Wait(waitCtx) }()

	select {
	case <-ctx.Done():
		cancel()
		<-waitDone

		return ctx.Err()
	case <-retentionC:
		cancel()
		<-waitDone

		return p.runRetentionOnce(ctx)
	case <-recheckC:
		// Nothing happened, but the event order is worth another look, see reviewXIDs.
		cancel()
		<-waitDone

		return nil
	case err := <-waitDone:
		cancel()

		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("projector notification wait: %w", err)
		}

		return nil
	}
}

func (p *Projector) runRetentionOnce(ctx context.Context) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.RunRetention")
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	if p.runRetention == nil {
		return nil
	}

	// Archiving again would select incidents whose streams are gone but whose read model rows are kept.
	if len(p.parked) > 0 {
		p.log.WarnContext(ctx, "retention skipped: read models wait for a rebuild")

		return nil
	}

	// The archive commits inside runRetention, and the rebuild it makes necessary comes after. Record the
	// obligation first, or a process that stops in between would leave archived incidents in the read models
	// with nothing that says so. Nothing else can hold a flag at this point: retention is skipped while a
	// handler is parked, so clearing them all below drops no obligation.
	if err := p.setRebuildRequired(ctx, true); err != nil {
		return err
	}

	archived, err := p.runRetention(ctx)
	span.SetAttributes(attribute.Bool("projector.retention.archived", archived))

	// Only a confirmed no-op clears the flags. An error can hide an archive whose commit went through (the
	// acknowledgement lost or cancelled): then the rebuild is needed, and a flag left behind costs at worst one
	// that was not.
	if !archived && err == nil {
		// Survives a shutdown: a flag left behind costs a rebuild that nothing needs.
		clearCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		if clearErr := p.setRebuildRequired(clearCtx, false); clearErr != nil {
			p.log.WarnContext(ctx, "could not clear the rebuild flags after retention archived nothing",
				slog.String("error", clearErr.Error()))
		}
	}

	return handleRetentionResult(archived, err, func() error { return p.rebuildAfterArchive(ctx) })
}

func handleRetentionResult(archived bool, retentionErr error, rebuild func() error) error {
	if archived {
		if err := rebuild(); err != nil {
			return err
		}
	}

	if retentionErr != nil {
		return fmt.Errorf("projector retention: %w", retentionErr)
	}

	return nil
}

func (p *Projector) rebuildAfterArchive(ctx context.Context) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.RebuildAfterArchive",
		trace.WithAttributes(attribute.Int("projector.handlers", len(p.handlers))))
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	// Retention has committed: the archived incidents must leave every read model. Store that obligation
	// first, so that it survives a restart or another leader (initCheckpoints rebuilds handlers that are
	// flagged) and so that nothing is applied meanwhile. The stored version is kept: a replica running
	// older code must still see the projection as ahead of it.
	if err := p.markForRebuild(ctx); err != nil {
		return err
	}

	// A rebuild from events the projector cannot read would lose data: until the order is repaired the
	// read models stay as they are, and reviewXIDs rebuilds the parked handlers afterwards.
	report, err := p.checkXIDs(ctx, true)
	if err != nil {
		return err
	}

	if !report.OK() {
		p.refuseRebuild(ctx, "all", report)

		return nil
	}

	p.log.InfoContext(ctx, "retention archived incidents, rebuilding read models")

	for _, handler := range p.handlers {
		if err := p.resetProjection(ctx, handler); err != nil {
			return err
		}

		delete(p.parked, handler.Name())
	}

	return p.catchUp(ctx)
}

// markForRebuild stores that every handler has to be rebuilt: initCheckpoints does it, on this instance or
// any other, as soon as the event order allows. The handlers
// are parked here until then.
// setRebuildRequired sets or clears the rebuild flag of every handler.
func (p *Projector) setRebuildRequired(ctx context.Context, required bool) error {
	if len(p.handlers) == 0 {
		return nil // nothing is projected, so nothing is rebuilt
	}

	names := make([]string, 0, len(p.handlers))

	for _, h := range p.handlers {
		names = append(names, h.Name())
	}

	if _, err := p.pool.Exec(ctx,
		`UPDATE eventsourcing.projection_checkpoint SET rebuild_required = $1 WHERE name = ANY($2)`, required, names,
	); err != nil {
		return fmt.Errorf("set rebuild_required=%t: %w", required, err)
	}

	return nil
}

func (p *Projector) markForRebuild(ctx context.Context) error {
	names := make([]string, 0, len(p.handlers))

	for _, h := range p.handlers {
		names = append(names, h.Name())
	}

	if err := p.setRebuildRequired(ctx, true); err != nil {
		return err
	}

	if p.parked == nil {
		p.parked = make(map[string]bool)
	}

	for _, name := range names {
		p.parked[name] = true
	}

	return nil
}

// sleep waits for d or until ctx is cancelled. Returns false when ctx is done.
func (p *Projector) sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		select {
		case <-ctx.Done():
			return false
		default:
			return true
		}
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// catchUp reads all new events from each handler's checkpoint and applies them.
func (p *Projector) catchUp(ctx context.Context) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.CatchUp",
		trace.WithAttributes(attribute.Int("projector.handlers", len(p.handlers))))
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	slog.DebugContext(ctx, "catch-up starting")

	start := time.Now()

	var totalApplied int

	for _, h := range p.handlers {
		// A handler whose rebuild was refused keeps the read model it has, and nothing is applied to it
		// until the event order is repaired: new logic on old data would be neither version.
		if p.parked[h.Name()] {
			continue
		}

		handlerAttr := attribute.String("handler", h.Name())

		cursor, err := p.loadCheckpoint(ctx, h.Name())
		if err != nil {
			p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "checkpoint")))
			return err
		}

		var handlerApplied int

		for {
			events, next, err := p.store.Read(ctx, cursor, batchSize)
			if err != nil {
				p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "read")))
				return fmt.Errorf("projector read for %s: %w", h.Name(), err)
			}

			if len(events) == 0 {
				break
			}

			for _, e := range events {
				if !h.Handles(e.StreamType, e.EventType) {
					continue
				}

				if err := p.applyWithDeadLetter(ctx, h, e); err != nil {
					span.RecordError(err,
						trace.WithAttributes(
							attribute.String("projector.handler", h.Name()),
							attribute.String("event.stream_type", e.StreamType),
							attribute.String("event.stream_id", e.StreamID.String()),
							attribute.String("event.type", e.EventType),
							attribute.Int("event.version", e.Version),
						))
					p.log.ErrorContext(ctx, "handler failed after retries",
						slog.String("handler", h.Name()),
						slog.String("error", err.Error()))
					p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "apply")))

					if halt, ok := h.(haltOnErrorHandler); ok && halt.HaltOnError() {
						return fmt.Errorf("projection %s halted on event %s: %w", h.Name(), e.EventType, err)
					}
					// park the event and continue — the projection is now known-incomplete
					if parkErr := p.parkDeadLetter(ctx, h.Name(), next, e, err); parkErr != nil {
						span.RecordError(parkErr,
							trace.WithAttributes(
								attribute.String("projector.handler", h.Name()),
								attribute.String("projector.error_type", "dead_letter"),
								attribute.String("event.stream_type", e.StreamType),
								attribute.String("event.stream_id", e.StreamID.String()),
								attribute.String("event.type", e.EventType),
								attribute.Int("event.version", e.Version),
							))
						p.log.ErrorContext(ctx, "failed to park dead letter", slog.String("error", parkErr.Error()))
					} else {
						p.deadLetters.Add(ctx, 1, metric.WithAttributes(handlerAttr))
					}
				} else {
					handlerApplied++

					p.eventsApplied.Add(ctx, 1, metric.WithAttributes(handlerAttr))
				}
			}

			if err := p.saveCheckpoint(ctx, h.Name(), next); err != nil {
				p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "checkpoint")))
				return err
			}

			cursor = next

			if len(events) < batchSize {
				break
			}
		}

		if handlerApplied > 0 {
			p.log.InfoContext(ctx, "projection caught up",
				slog.String("handler", h.Name()),
				slog.Int("applied", handlerApplied))
		}

		totalApplied += handlerApplied
	}

	if totalApplied > 0 {
		p.log.InfoContext(ctx, "catch-up complete", slog.Int("total_applied", totalApplied))
	}

	p.catchupDur.Record(ctx, time.Since(start).Seconds())
	span.SetAttributes(attribute.Int("projector.events.applied", totalApplied))

	return nil
}

func (p *Projector) applyWithDeadLetter(ctx context.Context, h Handler, e eventsourcing.Event) error {
	const maxAttempts = 3

	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := p.applyInTx(ctx, h, e); err != nil {
			lastErr = err

			if attempt < maxAttempts {
				time.Sleep(time.Duration(attempt*attempt) * 50 * time.Millisecond)
			}

			continue
		}

		return nil
	}

	return lastErr
}

func (p *Projector) applyInTx(ctx context.Context, h Handler, e eventsourcing.Event) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.ApplyEvent",
		trace.WithAttributes(
			attribute.String("projector.handler", h.Name()),
			attribute.String("event.stream_type", e.StreamType),
			attribute.String("event.stream_id", e.StreamID.String()),
			attribute.String("event.type", e.EventType),
			attribute.Int("event.version", e.Version),
		))
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}

	txCtx := context.WithValue(ctx, txKeyType{}, tx)
	if err := h.Apply(txCtx, e); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	return tx.Commit(ctx)
}

// txKeyType is the key projection handlers use to retrieve the transaction from context.
type txKeyType struct{}

// TxFromCtx returns the transaction the projector opened for this batch, if any.
func TxFromCtx(ctx context.Context) (interface {
	Exec(ctx context.Context, sql string, arguments ...any) (interface{ RowsAffected() int64 }, error)
	QueryRow(ctx context.Context, sql string, args ...any) interface{ Scan(dest ...any) error }
}, bool,
) {
	// Projection handlers use pgxpool.Pool directly to avoid coupling to pgx types.
	// They receive the pool via their constructor instead.
	return nil, false
}

// ──────────────────────────────────────────────────────────────────────────────
// Checkpoint management
// ──────────────────────────────────────────────────────────────────────────────

func (p *Projector) initCheckpoints(ctx context.Context) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.InitCheckpoints",
		trace.WithAttributes(attribute.Int("projector.handlers", len(p.handlers))))
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	p.parked = make(map[string]bool)

	// Checked at most once per call, and only when a handler is due for a rebuild.
	var xids *XIDReport

	for _, h := range p.handlers {
		var (
			storedVersion int
			required      bool
		)

		err := p.pool.QueryRow(ctx,
			`SELECT version, rebuild_required FROM eventsourcing.projection_checkpoint WHERE name = $1`,
			h.Name(),
		).Scan(&storedVersion, &required)
		if err != nil {
			// Not found — insert fresh checkpoint at zero.
			_, err = p.pool.Exec(ctx,
				`INSERT INTO eventsourcing.projection_checkpoint (name, version, cursor)
				 VALUES ($1, $2, NULL)
				 ON CONFLICT (name) DO NOTHING`,
				h.Name(), h.Version())
			if err != nil {
				return fmt.Errorf("init checkpoint %s: %w", h.Name(), err)
			}

			continue
		}

		switch {
		case storedVersion > h.Version():
			// Stored version is ahead of this build — a newer replica has already
			// upgraded the projection. Refuse to rebuild it back to an older schema.
			p.log.ErrorContext(ctx, "projection is newer than this build, refusing to rebuild",
				slog.String("handler", h.Name()),
				slog.Int("stored", storedVersion),
				slog.Int("build", h.Version()))

			return fmt.Errorf("%w: %s at v%d, build has v%d",
				errProjectionAhead, h.Name(), storedVersion, h.Version())
		case storedVersion < h.Version() || required:
			p.log.InfoContext(ctx, "projection has to be rebuilt",
				slog.String("handler", h.Name()),
				slog.Int("was", storedVersion),
				slog.Int("now", h.Version()),
				slog.Bool("rebuild_required", required))

			// A rebuild empties the read model and refills it from the events. Where the projector
			// cannot read all of them, that loses data: keep the read model and say why.
			if xids == nil {
				report, err := p.checkXIDs(ctx, true)
				if err != nil {
					return err
				}

				xids = &report
			}

			if !xids.OK() {
				p.refuseRebuild(ctx, h.Name(), *xids)
				p.parked[h.Name()] = true

				continue
			}

			if err := p.resetProjection(ctx, h); err != nil {
				return err
			}
		}
	}

	return nil
}

func (p *Projector) resetProjection(ctx context.Context, h Handler) (err error) {
	ctx, span := p.tracer.Start(ctx, "PostgresProjector.ResetProjection",
		trace.WithAttributes(
			attribute.String("projector.handler", h.Name()),
			attribute.Int("projector.handler_version", h.Version()),
		))
	defer func() {
		recordSpanError(span, err)
		span.End()
	}()

	if finisher, ok := h.(atomicRebuilder); ok {
		return p.rebuildAtomically(ctx, h, finisher)
	}

	// The cursor is cleared first. While the tables are emptied, Applied must not accept the old
	// cursor (an import would report done with its data missing). The new version is stored last: if
	// the reset fails or the process stops, the old version makes the next start reset again.
	_, err = p.pool.Exec(ctx,
		`UPDATE eventsourcing.projection_checkpoint SET cursor = NULL WHERE name = $1`,
		h.Name())
	if err != nil {
		return fmt.Errorf("clear checkpoint %s: %w", h.Name(), err)
	}

	if err := h.Reset(ctx); err != nil {
		return fmt.Errorf("reset projection %s: %w", h.Name(), err)
	}

	_, err = p.pool.Exec(ctx, `
		DELETE FROM eventsourcing.projection_dead_letter WHERE projection = $1`,
		h.Name())
	if err != nil {
		return fmt.Errorf("clear dead letters %s: %w", h.Name(), err)
	}

	_, err = p.pool.Exec(ctx,
		`UPDATE eventsourcing.projection_checkpoint SET version = $1, rebuild_required = false WHERE name = $2`,
		h.Version(), h.Name())

	return err
}

// rebuildAtomically empties the read model of h and refills it from the whole event stream in a single
// transaction. Readers use their own connections: until the commit they keep seeing the model as it was,
// after it the rebuilt one, and never a half-replayed history. The cursor, the version and the dead letters
// change in the same transaction. A rebuild that fails rolls back and leaves all of it as it was, so the next
// start rebuilds again. What is appended meanwhile is projected by the next catch-up, from the cursor stored
// here.
//
// An event that fails to apply stops the rebuild, whatever HaltOnError says: a failed statement leaves the
// transaction unusable, so there is no retry and no dead letter.
func (p *Projector) rebuildAtomically(ctx context.Context, h Handler, finisher atomicRebuilder) error {
	handlerAttr := attribute.String("handler", h.Name())

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin rebuild of %s: %w", h.Name(), err)
	}

	// Does nothing once the transaction has committed.
	defer func() { _ = tx.Rollback(ctx) }()

	txCtx := context.WithValue(context.WithValue(ctx, txKeyType{}, tx), rebuildKeyType{}, struct{}{})

	if err := h.Reset(txCtx); err != nil {
		return fmt.Errorf("reset projection %s: %w", h.Name(), err)
	}

	var (
		cursor  outbound.Cursor
		applied int
	)

	for {
		events, next, err := p.store.Read(ctx, cursor, batchSize)
		if err != nil {
			p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "read")))

			return fmt.Errorf("projector read for %s: %w", h.Name(), err)
		}

		if len(events) == 0 {
			break
		}

		for _, e := range events {
			if !h.Handles(e.StreamType, e.EventType) {
				continue
			}

			if err := h.Apply(txCtx, e); err != nil {
				p.handlerErrors.Add(ctx, 1, metric.WithAttributes(handlerAttr, attribute.String("type", "apply")))
				p.log.ErrorContext(ctx, "rebuild failed, keeping the previous read model",
					slog.String("handler", h.Name()),
					slog.String("event_type", e.EventType),
					slog.String("error", err.Error()))

				return fmt.Errorf("projection %s halted on event %s: %w", h.Name(), e.EventType, err)
			}

			applied++
		}

		cursor = next
	}

	if err := finisher.FinishRebuild(txCtx); err != nil {
		return fmt.Errorf("finish rebuild of %s: %w", h.Name(), err)
	}

	if _, err := tx.Exec(
		ctx,
		`DELETE FROM eventsourcing.projection_dead_letter WHERE projection = $1`,
		h.Name(),
	); err != nil {
		return fmt.Errorf("clear dead letters %s: %w", h.Name(), err)
	}

	if _, err := tx.Exec(
		ctx,
		`UPDATE eventsourcing.projection_checkpoint SET cursor = $1, version = $2, rebuild_required = false WHERE name = $3`,
		[]byte(cursor),
		h.Version(),
		h.Name(),
	); err != nil {
		return fmt.Errorf("store checkpoint %s: %w", h.Name(), err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rebuild of %s: %w", h.Name(), err)
	}

	p.eventsApplied.Add(ctx, int64(applied), metric.WithAttributes(handlerAttr))

	return nil
}

func (p *Projector) loadCheckpoint(ctx context.Context, name string) (outbound.Cursor, error) {
	var raw []byte

	err := p.pool.QueryRow(ctx,
		`SELECT cursor FROM eventsourcing.projection_checkpoint WHERE name = $1`, name,
	).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("load checkpoint %s: %w", name, err)
	}

	return outbound.Cursor(raw), nil
}

func (p *Projector) saveCheckpoint(ctx context.Context, name string, cursor outbound.Cursor) error {
	_, err := p.pool.Exec(ctx,
		`UPDATE eventsourcing.projection_checkpoint SET cursor = $1 WHERE name = $2`,
		[]byte(cursor), name)

	return err
}

func (p *Projector) parkDeadLetter(
	ctx context.Context,
	projection string,
	cursor outbound.Cursor,
	e eventsourcing.Event,
	cause error,
) error {
	data, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("marshal dead-letter event data: %w", err)
	}

	_, err = p.pool.Exec(ctx, `
		INSERT INTO eventsourcing.projection_dead_letter
		  (projection, cursor, stream_type, stream_id, version, error, attempts, parked_at)
		VALUES ($1, $2, $3, $4, $5, $6, 3, now())
		ON CONFLICT (projection, stream_type, stream_id, version) DO UPDATE
		  SET error = EXCLUDED.error, attempts = eventsourcing.projection_dead_letter.attempts + 1,
		      parked_at = now()`,
		projection, []byte(cursor), e.StreamType, e.StreamID, e.Version,
		fmt.Sprintf("%v | data: %s", cause, data),
	)

	return err
}

// Applied implements outbound.ProjectionProgress: every handler's checkpoint must have reached the
// cursor. The checkpoints live in the database, so this is also right when another pod runs the
// projector.
func (p *Projector) Applied(ctx context.Context, cursor outbound.Cursor) (bool, error) {
	order, ok := p.store.(outbound.CursorOrder)
	if !ok {
		return false, errors.New("projector: the event store cannot compare cursors")
	}

	for _, h := range p.handlers {
		// Cursor and version in one statement: a rebuild in between would pair one with the other's reset.
		// A handler whose rebuild was refused keeps a cursor of the old version, which may be ahead of
		// events it has not seen: it has applied nothing until its version is stored.
		var (
			have     []byte
			version  int
			required bool
		)

		if err := p.pool.QueryRow(
			ctx,
			`SELECT cursor, version, rebuild_required FROM eventsourcing.projection_checkpoint WHERE name = $1`,
			h.Name(),
		).Scan(&have, &version, &required); err != nil {
			return false, fmt.Errorf("load checkpoint %s: %w", h.Name(), err)
		}

		if version < h.Version() || required {
			return false, nil
		}

		if !order.CursorReached(outbound.Cursor(have), cursor) {
			return false, nil
		}
	}

	return true, nil
}

var _ outbound.ProjectionProgress = (*Projector)(nil)
