package cli

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
)

// xidCheckMode says what the server does at startup when the event order is broken, see
// projection.XIDReport.
type xidCheckMode string

const (
	// xidCheckFail refuses to start.
	xidCheckFail xidCheckMode = "fail"
	// xidCheckWarn logs the problem as an error and starts.
	xidCheckWarn xidCheckMode = "warn"
	// xidCheckOff does not check.
	xidCheckOff xidCheckMode = "off"
)

func parseXIDCheckMode(s string) (xidCheckMode, error) {
	switch mode := xidCheckMode(s); mode {
	case xidCheckFail, xidCheckWarn, xidCheckOff:
		return mode, nil
	default:
		return "", fmt.Errorf("event-store.xid-check: %q is not one of fail, warn, off", s)
	}
}

// checkEventOrder looks for events and cursors the projector can never reach, before the projector
// starts. In mode warn the server starts anyway: the projector refuses the rebuilds that would lose
// data, and the problem stays visible in the logs and the metrics.
func checkEventOrder(ctx context.Context, pool *pgxpool.Pool, mode xidCheckMode) error {
	if mode == xidCheckOff {
		return nil
	}

	report, err := projection.CheckXIDs(ctx, pool)
	if err != nil {
		// A check that cannot run must not keep a healthy server down.
		slog.WarnContext(ctx, "could not check the event order", slog.String("error", err.Error()))

		return nil
	}

	if report.OK() {
		slog.InfoContext(ctx, "event order checked: every event is readable by this cluster")

		return nil
	}

	attrs := append([]slog.Attr{
		slog.String("problem", report.Summary()),
		slog.String("mode", string(mode)),
		slog.String(
			"hint",
			"usually a dump and restore into a cluster with a lower transaction counter; see docs/development/Event Order After a Restore.md",
		),
	}, report.Attrs()...)

	slog.LogAttrs(ctx, slog.LevelError, "the event store holds events this cluster cannot read", attrs...)

	if mode == xidCheckFail {
		return fmt.Errorf("%w: %s", projection.ErrUnreadableEvents, report.Summary())
	}

	return nil
}
