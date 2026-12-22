package service

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

// ResourceService handles write-side operations for the Resource aggregate.
type ResourceService struct {
	tx             outbound.Transactor
	repo           outbound.ResourceRepository
	incidents      outbound.IncidentRepository
	schadenplaetze outbound.SchadenplatzRepository
	access         outbound.IncidentAccessChecker
	clock          outbound.Clock
	ids            outbound.IDs
	notifier       outbound.EventNotifier
	tracer         trace.Tracer
}

var _ inbound.ResourceService = (*ResourceService)(nil)

func NewResourceService(
	tx outbound.Transactor,
	repo outbound.ResourceRepository,
	incidents outbound.IncidentRepository,
	schadenplaetze outbound.SchadenplatzRepository,
	access outbound.IncidentAccessChecker,
	clock outbound.Clock,
	ids outbound.IDs,
	notifier outbound.EventNotifier,
) *ResourceService {
	return &ResourceService{
		tx:             tx,
		repo:           repo,
		incidents:      incidents,
		schadenplaetze: schadenplaetze,
		access:         access,
		clock:          clock,
		ids:            ids,
		notifier:       notifier,
		tracer:         otel.Tracer("github.com/f-eld-ch/sitrep/service"),
	}
}

// AlertResource creates a new Resource assigned to a Schadenplatz.
// If input.SchadenplatzID is nil the incident's default Schadenplatz is used.
func (s *ResourceService) AlertResource(
	ctx context.Context,
	input inbound.AlertResourceInput,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	ctx, span := s.tracer.Start(ctx, "ResourceService.AlertResource",
		trace.WithAttributes(attribute.String("incident.id", input.IncidentID.String())))
	defer span.End()

	id := shared.ResourceID(s.ids.New())

	at := s.clock.Now()
	if input.OccurredAt != nil {
		at = *input.OccurredAt
	}

	var res *resource.Resource

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := requireIncidentAccess(ctx, s.access, actor, input.IncidentID, access.IncidentWrite); err != nil {
			return err
		}

		inc, err := s.incidents.Load(ctx, input.IncidentID)
		if err != nil {
			return err
		}

		if !inc.IsOpen() {
			return shared.ErrIncidentNotOpen
		}

		schadenplatzID := input.SchadenplatzID
		if schadenplatzID != nil {
			if err := s.requireSchadenplatzOf(ctx, input.IncidentID, *schadenplatzID); err != nil {
				return err
			}
		}

		if schadenplatzID == nil {
			defID := inc.DefaultSchadenplatzID()
			if defID == nil {
				return shared.ValidationError{Field: "schadenplatzId", Message: "incident has no default Schadenplatz"}
			}

			schadenplatzID = defID
		}

		res = resource.New(id)
		if err := res.Alert(
			input.IncidentID,
			*schadenplatzID,
			input.Formation,
			input.Name,
			input.Size,
			input.PersonnelCount,
			input.Hauptaufgabe,
			input.Contact,
			input.HomeLocation,
			input.SourceMessageID,
			actor.Sub,
			at,
		); err != nil {
			return err
		}

		_, err = s.repo.Save(ctx, res)

		return err
	})
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return inbound.ResourceState{}, err
	}

	span.SetAttributes(attribute.String("resource.id", id.String()))

	_ = s.notifier.Notify(ctx)

	return stateFromResource(res), nil
}

// MarkResourceReady transitions the resource from AUFGEBOTEN to EINSATZBEREIT.
func (s *ResourceService) MarkResourceReady(
	ctx context.Context,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.MarkResourceReady",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.MarkReady(actor.Sub, t)
		},
	)
}

// DeployResource transitions the resource from EINSATZBEREIT to EINGESETZT.
func (s *ResourceService) DeployResource(
	ctx context.Context,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.DeployResource",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.Deploy(actor.Sub, t)
		},
	)
}

// StandDownResource transitions the resource from EINGESETZT back to EINSATZBEREIT.
func (s *ResourceService) StandDownResource(
	ctx context.Context,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.StandDownResource",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.StandDown(actor.Sub, t)
		},
	)
}

// ReactivateResource returns a relieved resource to AUFGEBOTEN on the incident's default
// Schadenplatz so it can be deployed again, e.g. on the next day of a multi-day operation.
// The deployment history is kept.
func (s *ResourceService) ReactivateResource(
	ctx context.Context,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.transitionWithIncident(
		ctx,
		"ResourceService.ReactivateResource",
		id,
		at,
		actor,
		func(_ context.Context, res *resource.Resource, inc *incident.Incident, t time.Time) error {
			defID := inc.DefaultSchadenplatzID()
			if defID == nil {
				return shared.ValidationError{
					Field:   "schadenplatzId",
					Message: "incident has no default Schadenplatz",
				}
			}

			return res.Reactivate(*defID, actor.Sub, t)
		},
	)
}

// RelieveResource permanently terminates the resource's assignment.
func (s *ResourceService) RelieveResource(
	ctx context.Context,
	id shared.ResourceID,
	successorID *shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	ctx, span := s.tracer.Start(ctx, "ResourceService.RelieveResource",
		trace.WithAttributes(attribute.String("resource.id", id.String())))
	defer span.End()

	resolvedAt := s.resolveAt(at)

	var res *resource.Resource

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		res, err = s.repo.Load(ctx, id)
		if err != nil {
			return err
		}

		if err := requireIncidentAccess(ctx, s.access, actor, res.IncidentID(), access.IncidentWrite); err != nil {
			return err
		}

		inc, err := s.incidents.Load(ctx, res.IncidentID())
		if err != nil {
			return err
		}

		if !inc.IsOpen() {
			return shared.ErrIncidentNotOpen
		}

		if err := res.Relieve(successorID, actor.Sub, resolvedAt); err != nil {
			return err
		}

		if _, err = s.repo.Save(ctx, res); err != nil {
			return err
		}

		// Link the predecessor on the successor resource if provided.
		if successorID != nil {
			successor, err := s.loadSuccessorOf(ctx, res.IncidentID(), *successorID)
			if err != nil {
				return err
			}

			if err := successor.LinkSuccession(id, actor.Sub, resolvedAt); err != nil {
				return err
			}

			_, err = s.repo.Save(ctx, successor)

			return err
		}

		return nil
	})
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return inbound.ResourceState{}, err
	}

	_ = s.notifier.Notify(ctx)

	return stateFromResource(res), nil
}

// ReassignResource moves the resource to a different Schadenplatz.
func (s *ResourceService) ReassignResource(
	ctx context.Context,
	id shared.ResourceID,
	schadenplatzID shared.SchadenplatzID,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.transitionWithIncident(
		ctx,
		"ResourceService.ReassignResource",
		id,
		at,
		actor,
		func(ctx context.Context, res *resource.Resource, _ *incident.Incident, t time.Time) error {
			if err := s.requireSchadenplatzOf(ctx, res.IncidentID(), schadenplatzID); err != nil {
				return err
			}

			return res.Reassign(schadenplatzID, actor.Sub, t)
		},
	)
}

// UpdateDeploymentLocation sets or clears the precise operational position.
func (s *ResourceService) UpdateDeploymentLocation(
	ctx context.Context,
	id shared.ResourceID,
	loc *resource.DeploymentLocation,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.UpdateDeploymentLocation",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.UpdateDeploymentLocation(loc, actor.Sub, t)
		},
	)
}

// ChangeHauptaufgabe updates the primary task description.
func (s *ResourceService) ChangeHauptaufgabe(
	ctx context.Context,
	id shared.ResourceID,
	hauptaufgabe string,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.ChangeHauptaufgabe",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.ChangeHauptaufgabe(hauptaufgabe, actor.Sub, t)
		},
	)
}

// UpdateContact changes the resource's communication details.
func (s *ResourceService) UpdateContact(
	ctx context.Context,
	id shared.ResourceID,
	contact resource.Contact,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.UpdateContact",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.UpdateContact(contact, actor.Sub, t)
		},
	)
}

// UpdatePersonnelCount corrects the resource's headcount.
func (s *ResourceService) UpdatePersonnelCount(
	ctx context.Context,
	id shared.ResourceID,
	count int,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.UpdatePersonnelCount",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.UpdatePersonnelCount(count, actor.Sub, t)
		},
	)
}

// Rename corrects the resource's name.
func (s *ResourceService) Rename(
	ctx context.Context,
	id shared.ResourceID,
	name string,
	at *time.Time,
	actor identity.Actor,
) (inbound.ResourceState, error) {
	return s.simpleTransition(
		ctx,
		"ResourceService.Rename",
		id,
		at,
		actor,
		func(res *resource.Resource, t time.Time) error {
			return res.Rename(name, actor.Sub, t)
		},
	)
}

func (s *ResourceService) resolveAt(at *time.Time) time.Time {
	if at != nil {
		return *at
	}

	return s.clock.Now()
}

// requireSchadenplatzOf makes sure the Schadenplatz exists, belongs to the incident and is not
// merged. An id that matches no site, or a site of another incident, is invalid input; the two
// cases are not told apart so that the existence of another incident's sites is not revealed.
func (s *ResourceService) requireSchadenplatzOf(
	ctx context.Context,
	incidentID shared.IncidentID,
	id shared.SchadenplatzID,
) error {
	notFound := shared.ValidationError{Field: "schadenplatzId", Message: "Schadenplatz not found in this incident"}

	sp, err := s.schadenplaetze.Load(ctx, id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return notFound
		}

		return err
	}

	if sp.IncidentID() != incidentID {
		return notFound
	}

	// A merged Schadenplatz is closed for changes; its work continues on the default one.
	if sp.IsMerged() {
		return shared.ValidationError{Field: "schadenplatzId", Message: "Schadenplatz was merged into another one"}
	}

	return nil
}

// loadSuccessorOf loads the resource that takes over from a resource of the incident. The actor
// was only checked for access to that incident, so a resource of another incident must not be
// changed or returned. An id that matches no resource and a resource of another incident fail
// with the same bare shared.ErrNotFound, text included (the repository's own error names the id),
// so that the existence of another incident's resources is not revealed.
func (s *ResourceService) loadSuccessorOf(
	ctx context.Context,
	incidentID shared.IncidentID,
	id shared.ResourceID,
) (*resource.Resource, error) {
	successor, err := s.repo.Load(ctx, id)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, shared.ErrNotFound
		}

		return nil, err
	}

	if successor.IncidentID() != incidentID {
		return nil, shared.ErrNotFound
	}

	return successor, nil
}

// simpleTransition handles the common load-access-mutate-save pattern for resource commands.
func (s *ResourceService) simpleTransition(
	ctx context.Context,
	spanName string,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
	fn func(*resource.Resource, time.Time) error,
) (inbound.ResourceState, error) {
	return s.transitionWithIncident(ctx, spanName, id, at, actor,
		func(_ context.Context, res *resource.Resource, _ *incident.Incident, t time.Time) error {
			return fn(res, t)
		})
}

// transitionWithIncident is simpleTransition for commands that also need the owning incident,
// e.g. to resolve its default Schadenplatz.
func (s *ResourceService) transitionWithIncident(
	ctx context.Context,
	spanName string,
	id shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
	fn func(context.Context, *resource.Resource, *incident.Incident, time.Time) error,
) (inbound.ResourceState, error) {
	ctx, span := s.tracer.Start(ctx, spanName,
		trace.WithAttributes(attribute.String("resource.id", id.String())))
	defer span.End()

	resolvedAt := s.resolveAt(at)

	var res *resource.Resource

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		res, err = s.repo.Load(ctx, id)
		if err != nil {
			return err
		}

		if err := requireIncidentAccess(ctx, s.access, actor, res.IncidentID(), access.IncidentWrite); err != nil {
			return err
		}

		inc, err := s.incidents.Load(ctx, res.IncidentID())
		if err != nil {
			return err
		}

		if !inc.IsOpen() {
			return shared.ErrIncidentNotOpen
		}

		if err := fn(ctx, res, inc, resolvedAt); err != nil {
			return err
		}

		_, err = s.repo.Save(ctx, res)

		return err
	})
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return inbound.ResourceState{}, err
	}

	_ = s.notifier.Notify(ctx)

	return stateFromResource(res), nil
}

// HandOver relieves the predecessor and deploys the successor in a single transaction,
// transferring the predecessor's task and location to the successor.
// State is read directly from the aggregate — no read-model access.
func (s *ResourceService) HandOver(
	ctx context.Context,
	predecessorID shared.ResourceID,
	successorID shared.ResourceID,
	at *time.Time,
	actor identity.Actor,
) (inbound.HandOverState, error) {
	ctx, span := s.tracer.Start(ctx, "ResourceService.HandOver",
		trace.WithAttributes(
			attribute.String("predecessor.id", predecessorID.String()),
			attribute.String("successor.id", successorID.String()),
		))
	defer span.End()

	resolvedAt := s.resolveAt(at)

	var predecessor, successor *resource.Resource

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		predecessor, err = s.repo.Load(ctx, predecessorID)
		if err != nil {
			return err
		}

		if err := requireIncidentAccess(
			ctx,
			s.access,
			actor,
			predecessor.IncidentID(),
			access.IncidentWrite,
		); err != nil {
			return err
		}

		inc, err := s.incidents.Load(ctx, predecessor.IncidentID())
		if err != nil {
			return err
		}

		if !inc.IsOpen() {
			return shared.ErrIncidentNotOpen
		}

		successor, err = s.loadSuccessorOf(ctx, predecessor.IncidentID(), successorID)
		if err != nil {
			return err
		}

		// Relieve the predecessor; its hauptaufgabe and deploymentLocation remain set
		// in memory after this call — Relieve does not clear them.
		succID := successorID
		if err := predecessor.Relieve(&succID, actor.Sub, resolvedAt); err != nil {
			return err
		}

		// Take over: link, inherit task/location, advance to EINGESETZT.
		if err := successor.TakeOver(
			predecessorID,
			predecessor.Hauptaufgabe(),
			predecessor.DeploymentLocation(),
			actor.Sub,
			resolvedAt,
		); err != nil {
			return err
		}

		if _, err = s.repo.Save(ctx, predecessor); err != nil {
			return err
		}

		if _, err = s.repo.Save(ctx, successor); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		span.RecordError(err)
		recordSpanError(span, err)

		return inbound.HandOverState{}, err
	}

	span.SetAttributes(
		attribute.String("predecessor.status", string(predecessor.Status())),
		attribute.String("successor.status", string(successor.Status())),
	)

	_ = s.notifier.Notify(ctx)

	return inbound.HandOverState{
		Relieved:  stateFromResource(predecessor),
		Successor: stateFromResource(successor),
	}, nil
}

func stateFromResource(res *resource.Resource) inbound.ResourceState {
	return inbound.ResourceState{
		ID:                 res.ID(),
		IncidentID:         res.IncidentID(),
		SchadenplatzID:     res.SchadenplatzID(),
		Formation:          res.Formation(),
		Name:               res.Name(),
		Size:               res.Size(),
		PersonnelCount:     res.PersonnelCount(),
		Hauptaufgabe:       res.Hauptaufgabe(),
		Contact:            res.Contact(),
		HomeLocation:       res.HomeLocation(),
		DeploymentLocation: res.DeploymentLocation(),
		Status:             res.Status(),
		StatusAt:           res.StatusAt(),
		AlertedAt:          res.AlertedAt(),
		ReadyAt:            res.ReadyAt(),
		DeployedAt:         res.DeployedAt(),
		StoodDownAt:        res.StoodDownAt(),
		RelievedAt:         res.RelievedAt(),
		EinsatzBeginn:      res.EinsatzBeginn(),
		EinsatzEnde:        res.EinsatzEnde(),
		PredecessorID:      res.PredecessorID(),
		SuccessorID:        res.SuccessorID(),
		SourceMessageID:    res.SourceMessageID(),
		DeploymentHistory:  res.DeploymentHistory(),
	}
}
