package service

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// TourService records which tours of the UI each user has completed.
type TourService struct {
	repo   outbound.TourCompletionRepository
	clock  outbound.Clock
	tracer trace.Tracer
}

var _ inbound.TourService = (*TourService)(nil)

func NewTourService(repo outbound.TourCompletionRepository, clock outbound.Clock) *TourService {
	return &TourService{
		repo:   repo,
		clock:  clock,
		tracer: otel.Tracer("github.com/f-eld-ch/sitrep/service"),
	}
}

// ListTourCompletions returns the tours the actor has completed, ordered by tour ID.
func (s *TourService) ListTourCompletions(ctx context.Context, actor identity.Actor) ([]inbound.TourCompletion, error) {
	ctx, span := s.tracer.Start(ctx, "TourService.ListTourCompletions")
	defer span.End()

	slog.DebugContext(ctx, "listing tour completions", slog.String("actor", actor.Sub))

	rows, err := s.repo.ListTourCompletions(ctx, actor.Sub)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)
		logIfUnexpected(ctx, "ListTourCompletions", err)

		return nil, err
	}

	out := make([]inbound.TourCompletion, 0, len(rows))
	for _, r := range rows {
		out = append(out, toTourCompletion(r))
	}

	span.SetAttributes(attribute.Int("tour.completions", len(out)))

	return out, nil
}

// RecordTourCompletion records that the actor completed a version of a tour, at the time of the
// clock, and returns the completion as stored. Completing an older version than the one recorded
// changes nothing and returns the recorded one.
func (s *TourService) RecordTourCompletion(
	ctx context.Context,
	tourID string,
	version int,
	actor identity.Actor,
) (inbound.TourCompletion, error) {
	ctx, span := s.tracer.Start(ctx, "TourService.RecordTourCompletion",
		trace.WithAttributes(
			attribute.String("tour.id", tourID),
			attribute.Int("tour.version", version),
		))
	defer span.End()

	slog.DebugContext(ctx, "recording tour completion",
		slog.String("tour_id", tourID),
		slog.Int("version", version),
		slog.String("actor", actor.Sub))

	completion, err := s.recordTourCompletion(ctx, tourID, version, actor)
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)
		logIfUnexpected(ctx, "RecordTourCompletion", err, slog.String("tour_id", tourID))

		return inbound.TourCompletion{}, err
	}

	span.SetAttributes(attribute.Int("tour.stored_version", completion.Version))

	return completion, nil
}

func (s *TourService) recordTourCompletion(
	ctx context.Context,
	tourID string,
	version int,
	actor identity.Actor,
) (inbound.TourCompletion, error) {
	if err := validateTourCompletion(tourID, version); err != nil {
		return inbound.TourCompletion{}, err
	}

	if err := s.repo.SaveTourCompletion(ctx, actor.Sub, tourID, version, s.clock.Now()); err != nil {
		return inbound.TourCompletion{}, err
	}

	// Read back what is stored: after completing an older version, that is the newer one.
	rows, err := s.repo.ListTourCompletions(ctx, actor.Sub)
	if err != nil {
		return inbound.TourCompletion{}, err
	}

	for _, r := range rows {
		if r.TourID == tourID {
			return toTourCompletion(r), nil
		}
	}

	return inbound.TourCompletion{}, fmt.Errorf("tour %q is not stored after completing it", tourID)
}

func toTourCompletion(r outbound.TourCompletion) inbound.TourCompletion {
	return inbound.TourCompletion{TourID: r.TourID, Version: r.Version, CompletedAt: r.CompletedAt}
}

func validateTourCompletion(tourID string, version int) error {
	if tourID == "" {
		return shared.ValidationError{Field: "tourId", Message: "must not be empty"}
	}

	if version < 1 {
		return shared.ValidationError{Field: "version", Message: "must be at least 1"}
	}

	return nil
}
