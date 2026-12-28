package service

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

const (
	retentionBatchSize          = 100
	manuallyDeletedArchiveAfter = 7 * 24 * time.Hour
)

// RetentionResult reports completed retention work. Archived indicates that
// read models need rebuilding because live event streams were removed.
type RetentionResult struct {
	Closed   int
	Archived int
}

// RetentionService applies automatic incident lifecycle retention.
type RetentionService struct {
	tx        outbound.Transactor
	incidents outbound.IncidentRepository
	retention outbound.IncidentRetention
	clock     outbound.Clock
	notifier  outbound.EventNotifier
	blobs     outbound.BlobStore
	batchSize int

	unfinished       outbound.UnfinishedImportFinder
	unfinishedMaxAge time.Duration
	importGuard      UnfinishedImportGuard
	tracer           trace.Tracer
}

func NewRetentionService(
	tx outbound.Transactor,
	incidents outbound.IncidentRepository,
	retention outbound.IncidentRetention,
	clock outbound.Clock,
	notifier outbound.EventNotifier,
) *RetentionService {
	return &RetentionService{
		tx: tx, incidents: incidents, retention: retention, clock: clock, notifier: notifier,
		batchSize: retentionBatchSize,
		tracer:    otel.Tracer("github.com/f-eld-ch/sitrep/service"),
	}
}

// WithBlobStore sets the BlobStore used to delete blobs during incident archive.
func (s *RetentionService) WithBlobStore(blobs outbound.BlobStore) *RetentionService {
	s.blobs = blobs
	return s
}

// UnfinishedImportGuard is what retention asks the import service before it removes what an import
// left behind, and tells it afterwards.
type UnfinishedImportGuard interface {
	// StillUnfinished is asked inside the archive transaction, right before the incident is archived.
	// It is false when the import finished after the candidates were listed, or when one is running (or
	// was continued) right now: an old start time alone does not make an import abandoned.
	StillUnfinished(ctx context.Context, c outbound.UnfinishedImport) (bool, error)
	// ForgetIncident removes the staged file and manifest of the import that wrote the incident.
	ForgetIncident(ctx context.Context, incidentID shared.IncidentID)
}

// WithUnfinishedImports makes retention remove what unfinished imports left behind: the hidden,
// partly imported incident of an import that was discarded, or that started more than maxAge ago and
// never finished (maxAge zero: only the discarded ones). guard, when set, vets each candidate under
// the archive transaction and is told about each removed incident, so that what else the import left
// (its staged file and manifest) can go too.
func (s *RetentionService) WithUnfinishedImports(
	finder outbound.UnfinishedImportFinder,
	maxAge time.Duration,
	guard UnfinishedImportGuard,
) *RetentionService {
	s.unfinished, s.unfinishedMaxAge, s.importGuard = finder, maxAge, guard

	return s
}

// Run applies enabled retention policies. A zero dacutoffy count disables its policy.
func (s *RetentionService) Run(ctx context.Context, autoCloseDays, autoArchiveDays uint) (RetentionResult, error) {
	ctx, span := s.tracer.Start(ctx, "RetentionService.Run",
		trace.WithAttributes(
			attribute.Int("retention.auto_close_days", int(autoCloseDays)),
			attribute.Int("retention.auto_archive_days", int(autoArchiveDays)),
		))
	defer span.End()

	result := RetentionResult{}
	now := s.clock.Now()

	slog.DebugContext(ctx, "running incident retention",
		slog.Uint64("auto_close_days", uint64(autoCloseDays)),
		slog.Uint64("auto_archive_days", uint64(autoArchiveDays)))

	if autoCloseDays > 0 {
		cutoff := now.AddDate(0, 0, -int(autoCloseDays))

		ids, err := s.retention.OpenBefore(ctx, cutoff, s.batchSize)
		if err != nil {
			logIfUnexpected(ctx, "Retention.OpenBefore", err, slog.String("cutoff", cutoff.Format(time.RFC3339)))
			span.RecordError(err)
			recordSpanError(span, err)

			return result, err
		}

		slog.InfoContext(ctx, "incident retention auto-close candidates",
			slog.Int("count", len(ids)),
			slog.String("cutoff", cutoff.Format(time.RFC3339)),
			slog.Int("batch_size", s.batchSize))

		for _, id := range ids {
			closed, err := s.close(ctx, id, now)
			if err != nil {
				logIfUnexpected(ctx, "Retention.Close", err, slog.String("incident_id", id.String()))
				span.RecordError(err)
				recordSpanError(span, err)

				return result, err
			}

			if closed {
				result.Closed++

				slog.InfoContext(ctx, "incident automatically closed", slog.String("incident_id", id.String()))
			}
		}
	} else {
		slog.InfoContext(ctx, "incident retention auto-close disabled")
	}

	if autoArchiveDays > 0 {
		closedCutoff := now.AddDate(0, 0, -int(autoArchiveDays))
		deletedCutoff := now.Add(-manuallyDeletedArchiveAfter)

		ids, err := s.retention.ArchiveBefore(ctx, closedCutoff, deletedCutoff, s.batchSize)
		if err != nil {
			logIfUnexpected(
				ctx,
				"Retention.ArchiveBefore",
				err,
				slog.String("closed_cutoff", closedCutoff.Format(time.RFC3339)),
				slog.String("deleted_cutoff", deletedCutoff.Format(time.RFC3339)),
			)
			span.RecordError(err)
			recordSpanError(span, err)

			return result, err
		}

		slog.InfoContext(ctx, "incident retention archive candidates",
			slog.Int("count", len(ids)),
			slog.String("closed_cutoff", closedCutoff.Format(time.RFC3339)),
			slog.String("deleted_cutoff", deletedCutoff.Format(time.RFC3339)),
			slog.Int("batch_size", s.batchSize))

		for _, id := range ids {
			archived, err := s.archive(ctx, id, now)
			if err != nil {
				logIfUnexpected(ctx, "Retention.Archive", err, slog.String("incident_id", id.String()))
				span.RecordError(err)
				recordSpanError(span, err)

				return result, err
			}

			if archived {
				result.Archived++

				slog.InfoContext(ctx, "incident event streams archived", slog.String("incident_id", id.String()))
			}
		}
	} else {
		slog.InfoContext(ctx, "incident retention archive disabled")
	}

	// What unfinished imports left behind is archived like any other incident, in the same run, so
	// the read models are rebuilt once for all of it.
	removed, err := s.purgeUnfinishedImports(ctx, now)
	result.Archived += removed

	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return result, err
	}

	if result.Closed > 0 || result.Archived > 0 {
		if err := s.notifier.Notify(ctx); err != nil {
			span.RecordError(err)
			recordSpanError(span, err)

			return result, err
		}
	}

	span.SetAttributes(
		attribute.Int("retention.closed", result.Closed),
		attribute.Int("retention.archived", result.Archived),
	)
	slog.InfoContext(ctx, "incident retention complete",
		slog.Int("closed", result.Closed), slog.Int("archived", result.Archived))

	return result, nil
}

func (s *RetentionService) close(ctx context.Context, id shared.IncidentID, at time.Time) (bool, error) {
	closed := false
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		inc, err := s.incidents.Load(ctx, id)
		if err != nil {
			return err
		}

		if !inc.IsOpen() {
			return nil
		}

		if err := inc.Close(shared.ReasonAutoTimeout, "retention", at); err != nil {
			return err
		}

		_, err = s.incidents.Save(ctx, inc)
		closed = err == nil

		return err
	})

	return closed, err
}

func (s *RetentionService) archive(ctx context.Context, id shared.IncidentID, at time.Time) (bool, error) {
	archived := false

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		inc, err := s.incidents.Load(ctx, id)
		if err != nil {
			return err
		}

		if !inc.IsClosed() && !inc.IsDeleted() {
			return nil
		}

		if inc.IsClosed() {
			if err := inc.Delete(shared.DeleteReasonPurge, "retention", at); err != nil {
				return err
			}

			if _, err := s.incidents.Save(ctx, inc); err != nil {
				return err
			}
		}

		if err := s.retention.Archive(ctx, id, at); err != nil {
			return err
		}

		archived = true

		return nil
	})
	if err != nil {
		return false, err
	}

	// Best-effort blob deletion after the archive transaction commits.
	if archived && s.blobs != nil {
		prefix := "incidents/" + id.String() + "/"
		if delErr := s.blobs.DeletePrefix(ctx, prefix); delErr != nil {
			slog.WarnContext(ctx, "failed to delete blobs during incident archive",
				slog.String("incident_id", id.String()), slog.String("error", delErr.Error()))
		}
	}

	return archived, nil
}

// purgeUnfinishedImports archives the incidents that unfinished imports left behind. Such an
// incident is invisible to everyone (it only becomes visible in the last step of an import), so
// nobody loses anything; its events move to the archive tables like those of any archived incident.
// A failure on one incident does not stop the others; the first one is returned at the end.
func (s *RetentionService) purgeUnfinishedImports(ctx context.Context, now time.Time) (int, error) {
	if s.unfinished == nil {
		return 0, nil
	}

	var cutoff time.Time
	if s.unfinishedMaxAge > 0 {
		cutoff = now.Add(-s.unfinishedMaxAge)
	}

	candidates, err := s.unfinished.UnfinishedImports(ctx, cutoff, s.batchSize)
	if err != nil {
		logIfUnexpected(ctx, "Retention.UnfinishedImports", err)

		return 0, err
	}

	var (
		removed  int
		firstErr error
	)

	for _, c := range candidates {
		slog.InfoContext(ctx, "removing what an unfinished import left behind",
			slog.String("incident_id", c.IncidentID.String()),
			slog.String("import_id", c.ImportID),
			slog.Bool("discarded", c.Discarded))

		skipped := false

		err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
			// The list is a moment old: the import may have finished or been continued since.
			if s.importGuard != nil {
				still, err := s.importGuard.StillUnfinished(ctx, c)
				if err != nil {
					return err
				}

				if !still {
					skipped = true

					return nil
				}
			}

			return s.retention.Archive(ctx, c.IncidentID, now)
		})
		if err == nil && skipped {
			slog.InfoContext(ctx, "an import is not unfinished any more, leaving it",
				slog.String("incident_id", c.IncidentID.String()), slog.String("import_id", c.ImportID))

			continue
		}

		if err != nil {
			logIfUnexpected(
				ctx,
				"Retention.ArchiveUnfinishedImport",
				err,
				slog.String("incident_id", c.IncidentID.String()),
			)

			if firstErr == nil {
				firstErr = err
			}

			continue
		}

		removed++

		if s.blobs != nil {
			if delErr := s.blobs.DeletePrefix(ctx, "incidents/"+c.IncidentID.String()+"/"); delErr != nil {
				slog.WarnContext(ctx, "failed to delete blobs of an unfinished import",
					slog.String("incident_id", c.IncidentID.String()), slog.String("error", delErr.Error()))
			}
		}

		if s.importGuard != nil {
			s.importGuard.ForgetIncident(ctx, c.IncidentID)
		}
	}

	return removed, firstErr
}
