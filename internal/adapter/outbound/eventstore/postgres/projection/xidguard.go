package projection

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const (
	// xidCheckInterval is how often the leader looks at the event order while it runs.
	xidCheckInterval = time.Minute
	// xidLogInterval is how often a problem that persists is logged again.
	xidLogInterval = time.Hour
)

// checkXIDs runs CheckXIDs and remembers the result for the gauges.
func (p *Projector) checkXIDs(ctx context.Context, streams bool) (XIDReport, error) {
	report, err := checkOrder(ctx, p.pool, streams)
	if err != nil {
		return XIDReport{}, err
	}

	p.lastXIDCheck = time.Now()
	p.xidUnreadable.Store(report.Unreadable)
	p.xidAhead.Store(int64(len(report.AheadCursors)))
	p.xidOffset.Store(report.Offset)

	// Only a full check counts the streams; a quick one must not reset what the last full one found.
	if streams {
		p.xidMisordered.Store(report.MisorderedStreams)
	}

	p.xidChecked.Store(true)

	return report, nil
}

// refuseRebuild reports that a read model was not rebuilt, and why.
func (p *Projector) refuseRebuild(ctx context.Context, handler string, report XIDReport) {
	p.rebuildsRefused.Add(ctx, 1, metric.WithAttributes(attribute.String("handler", handler)))

	attrs := append([]slog.Attr{
		slog.String("handler", handler),
		slog.String("problem", report.Summary()),
		slog.String(
			"hint",
			"the read model is kept as it is until the event order is repaired; see docs/development/Event Order After a Restore.md",
		),
	}, report.Attrs()...)

	p.log.LogAttrs(
		ctx,
		slog.LevelError,
		"refusing to rebuild the read model: the event store holds events this projector cannot read",
		attrs...)
}

// reviewXIDs checks the event order now and then while this instance leads, so a problem shows up in the
// logs and in the gauges without a restart, and so that handlers whose rebuild was refused catch up once
// the order is repaired. A failing check never stops the projector: it is a diagnosis, not a dependency.
func (p *Projector) reviewXIDs(ctx context.Context) error {
	// Without handlers nothing is projected, so no event can be hidden from a read model.
	if len(p.handlers) == 0 {
		return nil
	}

	// The first review of a leadership always reports, even though initCheckpoints may have just checked.
	if p.xidReported && time.Since(p.lastXIDCheck) < p.xidCheckEvery {
		return nil
	}

	// The pass over every stream is for the first look of a leadership and while there is a problem or a
	// handler waits: a repaired counter alone does not mean the order is repaired. A healthy database is not
	// walked again every minute.
	report, err := p.checkXIDs(ctx, !p.xidReported || p.xidBroken || len(p.parked) > 0)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		p.log.WarnContext(ctx, "could not check the event order", slog.String("error", err.Error()))

		return nil
	}

	defer func() { p.xidReported = true }()

	switch {
	case !report.OK():
		if !p.xidBroken || time.Since(p.lastXIDLog) >= xidLogInterval {
			attrs := append([]slog.Attr{
				slog.String("problem", report.Summary()),
				slog.Int("handlers_waiting_for_rebuild", len(p.parked)),
			}, report.Attrs()...)

			p.log.LogAttrs(ctx, slog.LevelError, "the event store holds events this projector cannot read", attrs...)

			p.lastXIDLog = time.Now()
		}

		p.xidBroken = true
	case p.xidBroken:
		p.xidBroken = false

		p.log.InfoContext(ctx, "the event order is intact again")
	case !p.xidReported:
		p.log.InfoContext(ctx, "event order checked: every event is readable by this projector",
			slog.Uint64("xmin", report.Xmin), slog.Uint64("xmax", report.Xmax), slog.Int64("xid_offset", report.Offset),
			slog.Uint64("max_event_xid", report.MaxXID), slog.Int64("unreadable_events", report.Unreadable))
	}

	// Handlers that wait for a rebuild get it as soon as the order is repaired.
	if report.OK() && len(p.parked) > 0 {
		if err := p.initCheckpoints(ctx); err != nil {
			return fmt.Errorf("projector: rebuild waiting handlers: %w", err)
		}
	}

	return nil
}

// registerXIDGauges exposes what the last check found. Nothing is reported before the first check, and
// only the leader checks, so a standby reports nothing.
func (p *Projector) registerXIDGauges(meter metric.Meter) {
	_, _ = meter.Int64ObservableGauge(
		"eventstore.unreadable_events",
		metric.WithDescription(
			"Events with a transaction id this cluster has not issued; the projector never reads them (restore from another cluster)",
		),
		metric.WithUnit("{event}"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			if p.xidChecked.Load() {
				o.Observe(p.xidUnreadable.Load())
			}

			return nil
		}),
	)
	_, _ = meter.Int64ObservableGauge(
		"eventstore.misordered_streams",
		metric.WithDescription(
			"Streams in which an event has a higher transaction id than the next version; a replay would apply them out of order",
		),
		metric.WithUnit("{stream}"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			if p.xidChecked.Load() {
				o.Observe(p.xidMisordered.Load())
			}

			return nil
		}),
	)
	_, _ = meter.Int64ObservableGauge(
		"eventstore.cursors_ahead",
		metric.WithDescription(
			"Projections whose cursor is beyond the transaction ids of this cluster; they would never read new events",
		),
		metric.WithUnit("{projection}"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			if p.xidChecked.Load() {
				o.Observe(p.xidAhead.Load())
			}

			return nil
		}),
	)
	_, _ = meter.Int64ObservableGauge(
		"eventstore.xid_offset",
		metric.WithDescription(
			"Offset added to the transaction ids of new events; it grows after a restore from a cluster with a higher counter",
		),
		metric.WithUnit("{xid}"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			if p.xidChecked.Load() {
				o.Observe(p.xidOffset.Load())
			}

			return nil
		}),
	)
}

// WithXIDCheckInterval overrides how often the leader checks the event order (default: one minute).
// Set it to a shorter value in tests.
func WithXIDCheckInterval(d time.Duration) Option {
	return func(p *Projector) { p.xidCheckEvery = d }
}

// recheckXIDs returns a channel that fires when the leader should look at the event order again even if
// no event arrives: while a problem exists or a handler waits for a rebuild, so that a repair is noticed
// without a restart. It is nil while everything is fine, and the projector then waits for notifications only.
func (p *Projector) recheckXIDs() <-chan time.Time {
	if !p.xidBroken && len(p.parked) == 0 {
		return nil
	}

	return time.After(p.xidCheckEvery)
}
