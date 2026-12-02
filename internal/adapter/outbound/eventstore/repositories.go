// Package eventstore provides event-sourced repository implementations that work
// with any outbound.EventStore backend — Postgres, in-memory, or SQLite.
// Only the MessageCounter (which needs an atomic DB counter) is backend-specific
// and lives in the corresponding backend package.
package eventstore

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/feature"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/instance"
	"github.com/f-eld-ch/sitrep/internal/core/domain/layer"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// Compile-time assertions: all repositories satisfy their port interfaces.
var (
	_ outbound.IncidentRepository         = (*IncidentRepository)(nil)
	_ outbound.MessageRepository          = (*MessageRepository)(nil)
	_ outbound.LayerRepository            = (*LayerRepository)(nil)
	_ outbound.FeatureRepository          = (*FeatureRepository)(nil)
	_ outbound.IncidentAccessRepository   = (*IncidentAccessRepository)(nil)
	_ outbound.AccessGroupRepository      = (*AccessGroupRepository)(nil)
	_ outbound.GlobalAccessRepository     = (*GlobalAccessRepository)(nil)
	_ outbound.SchadenplatzRepository     = (*SchadenplatzRepository)(nil)
	_ outbound.ResourceRepository         = (*ResourceRepository)(nil)
	_ outbound.IncidentTransferRepository = (*IncidentTransferRepository)(nil)
	_ outbound.InstanceIdentityRepository = (*InstanceIdentityRepository)(nil)
)

// ──────────────────────────────────────────────────────────────────────────────
// Incident
// ──────────────────────────────────────────────────────────────────────────────

type IncidentRepository struct{ store outbound.EventStore }

func NewIncidentRepository(store outbound.EventStore) *IncidentRepository {
	return &IncidentRepository{store: store}
}

func (r *IncidentRepository) Load(ctx context.Context, id shared.IncidentID) (*incident.Incident, error) {
	inc := incident.New(id)
	if err := loadAggregate(ctx, r.store, inc, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("incident repository load %s: %w", id, err)
	}

	return inc, nil
}

func (r *IncidentRepository) Save(ctx context.Context, a *incident.Incident) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("incident repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Message
// ──────────────────────────────────────────────────────────────────────────────

type MessageRepository struct{ store outbound.EventStore }

func NewMessageRepository(store outbound.EventStore) *MessageRepository {
	return &MessageRepository{store: store}
}

func (r *MessageRepository) Load(ctx context.Context, id shared.MessageID) (*message.Message, error) {
	msg := message.New(id)
	if err := loadAggregate(ctx, r.store, msg, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("message repository load %s: %w", id, err)
	}

	return msg, nil
}

func (r *MessageRepository) LoadMany(ctx context.Context, ids []shared.MessageID) ([]*message.Message, error) {
	uuids := make([]uuid.UUID, len(ids))
	for i, id := range ids {
		uuids[i] = uuid.UUID(id)
	}

	streams, err := r.store.LoadMany(ctx, message.New(shared.MessageID{}).AggregateType(), uuids)
	if err != nil {
		return nil, fmt.Errorf("message repository load many: %w", err)
	}

	out := make([]*message.Message, 0, len(ids))

	for _, id := range ids {
		events := streams[uuid.UUID(id)]
		if len(events) == 0 {
			continue
		}

		msg := message.New(id)

		for _, e := range events {
			if err := eventsourcing.Apply(msg, e); err != nil {
				return nil, fmt.Errorf("message repository load many %s: %w", id, err)
			}
		}

		out = append(out, msg)
	}

	return out, nil
}

func (r *MessageRepository) Save(ctx context.Context, a *message.Message) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("message repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Layer
// ──────────────────────────────────────────────────────────────────────────────

type LayerRepository struct{ store outbound.EventStore }

func NewLayerRepository(store outbound.EventStore) *LayerRepository {
	return &LayerRepository{store: store}
}

func (r *LayerRepository) Load(ctx context.Context, id shared.LayerID) (*layer.Layer, error) {
	l := layer.New(id)
	if err := loadAggregate(ctx, r.store, l, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("layer repository load %s: %w", id, err)
	}

	return l, nil
}

func (r *LayerRepository) Save(ctx context.Context, a *layer.Layer) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("layer repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Feature
// ──────────────────────────────────────────────────────────────────────────────

type FeatureRepository struct{ store outbound.EventStore }

func NewFeatureRepository(store outbound.EventStore) *FeatureRepository {
	return &FeatureRepository{store: store}
}

type IncidentAccessRepository struct{ store outbound.EventStore }

func NewIncidentAccessRepository(store outbound.EventStore) *IncidentAccessRepository {
	return &IncidentAccessRepository{store: store}
}

func (r *IncidentAccessRepository) Load(ctx context.Context, id shared.IncidentID) (*access.IncidentAccess, error) {
	a := access.NewIncidentAccess(id)
	if err := loadAggregate(ctx, r.store, a, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("incident access repository load %s: %w", id, err)
	}

	return a, nil
}

func (r *IncidentAccessRepository) Save(ctx context.Context, a *access.IncidentAccess) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("incident access repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

type AccessGroupRepository struct{ store outbound.EventStore }

func NewAccessGroupRepository(store outbound.EventStore) *AccessGroupRepository {
	return &AccessGroupRepository{store: store}
}

func (r *AccessGroupRepository) Load(ctx context.Context, id uuid.UUID) (*access.AccessGroup, error) {
	a := access.NewAccessGroup(id)
	if err := loadAggregate(ctx, r.store, a, id); err != nil {
		return nil, fmt.Errorf("access group repository load %s: %w", id, err)
	}

	return a, nil
}

func (r *AccessGroupRepository) Save(ctx context.Context, a *access.AccessGroup) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("access group repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

type GlobalAccessRepository struct{ store outbound.EventStore }

func NewGlobalAccessRepository(store outbound.EventStore) *GlobalAccessRepository {
	return &GlobalAccessRepository{store: store}
}

func (r *GlobalAccessRepository) Load(ctx context.Context) (*access.GlobalAccess, error) {
	a := access.NewGlobalAccess()
	if err := loadAggregate(ctx, r.store, a, access.GlobalAccessID); err != nil {
		return nil, fmt.Errorf("global access repository load: %w", err)
	}

	return a, nil
}

func (r *GlobalAccessRepository) Save(ctx context.Context, a *access.GlobalAccess) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("global access repository save: %w", err)
	}

	return cursor, nil
}

func (r *FeatureRepository) Load(ctx context.Context, id shared.FeatureID) (*feature.Feature, error) {
	f := feature.New(id)
	if err := loadAggregate(ctx, r.store, f, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("feature repository load %s: %w", id, err)
	}

	return f, nil
}

func (r *FeatureRepository) Save(ctx context.Context, a *feature.Feature) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("feature repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Schadenplatz
// ──────────────────────────────────────────────────────────────────────────────

type SchadenplatzRepository struct{ store outbound.EventStore }

func NewSchadenplatzRepository(store outbound.EventStore) *SchadenplatzRepository {
	return &SchadenplatzRepository{store: store}
}

func (r *SchadenplatzRepository) Load(
	ctx context.Context,
	id shared.SchadenplatzID,
) (*schadenplatz.Schadenplatz, error) {
	s := schadenplatz.New(id)
	if err := loadAggregate(ctx, r.store, s, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("schadenplatz repository load %s: %w", id, err)
	}

	return s, nil
}

func (r *SchadenplatzRepository) Save(ctx context.Context, a *schadenplatz.Schadenplatz) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("schadenplatz repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Resource
// ──────────────────────────────────────────────────────────────────────────────

type ResourceRepository struct{ store outbound.EventStore }

func NewResourceRepository(store outbound.EventStore) *ResourceRepository {
	return &ResourceRepository{store: store}
}

func (r *ResourceRepository) Load(ctx context.Context, id shared.ResourceID) (*resource.Resource, error) {
	res := resource.New(id)
	if err := loadAggregate(ctx, r.store, res, uuid.UUID(id)); err != nil {
		return nil, fmt.Errorf("resource repository load %s: %w", id, err)
	}

	return res, nil
}

func (r *ResourceRepository) Save(ctx context.Context, a *resource.Resource) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("resource repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Shared helper
// ──────────────────────────────────────────────────────────────────────────────

func loadAggregate(ctx context.Context, store outbound.EventStore, a eventsourcing.Aggregate, id uuid.UUID) error {
	events, err := store.Load(ctx, a.AggregateType(), id)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		return shared.ErrNotFound
	}

	for _, e := range events {
		if err := eventsourcing.Apply(a, e); err != nil {
			return err
		}
	}

	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// IncidentTransfer
// ──────────────────────────────────────────────────────────────────────────────

type IncidentTransferRepository struct{ store outbound.EventStore }

func NewIncidentTransferRepository(store outbound.EventStore) *IncidentTransferRepository {
	return &IncidentTransferRepository{store: store}
}

func (r *IncidentTransferRepository) Load(
	ctx context.Context, incidentID shared.IncidentID,
) (*transfer.IncidentTransfer, error) {
	t := transfer.New(incidentID)
	if err := loadAggregate(ctx, r.store, t, transfer.StreamID(incidentID)); err != nil {
		return nil, fmt.Errorf("incident transfer repository load %s: %w", incidentID, err)
	}

	return t, nil
}

func (r *IncidentTransferRepository) Save(ctx context.Context, a *transfer.IncidentTransfer) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("incident transfer repository save %s: %w", a.Root().ID(), err)
	}

	return cursor, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Instance identity
// ──────────────────────────────────────────────────────────────────────────────

type InstanceIdentityRepository struct{ store outbound.EventStore }

func NewInstanceIdentityRepository(store outbound.EventStore) *InstanceIdentityRepository {
	return &InstanceIdentityRepository{store: store}
}

func (r *InstanceIdentityRepository) Load(ctx context.Context) (*instance.Identity, error) {
	a := instance.New()
	if err := loadAggregate(ctx, r.store, a, instance.IdentityID); err != nil {
		return nil, fmt.Errorf("instance identity repository load: %w", err)
	}

	return a, nil
}

func (r *InstanceIdentityRepository) Save(ctx context.Context, a *instance.Identity) (outbound.Cursor, error) {
	cursor, err := r.store.Append(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("instance identity repository save: %w", err)
	}

	return cursor, nil
}
