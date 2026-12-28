package outbound

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/feature"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/layer"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/domain/transfer"
)

// IncidentRepository loads and saves the Incident aggregate.
type IncidentRepository interface {
	Load(ctx context.Context, id shared.IncidentID) (*incident.Incident, error)
	Save(ctx context.Context, a *incident.Incident) (Cursor, error)
}

// MessageRepository loads and saves the Message aggregate.
type MessageRepository interface {
	Load(ctx context.Context, id shared.MessageID) (*message.Message, error)
	// LoadMany loads several messages in one round trip. A message that does not exist is left
	// out of the result.
	LoadMany(ctx context.Context, ids []shared.MessageID) ([]*message.Message, error)
	Save(ctx context.Context, a *message.Message) (Cursor, error)
}

// LayerRepository loads and saves the Layer aggregate.
type LayerRepository interface {
	Load(ctx context.Context, id shared.LayerID) (*layer.Layer, error)
	Save(ctx context.Context, a *layer.Layer) (Cursor, error)
}

// FeatureRepository loads and saves the Feature aggregate.
type FeatureRepository interface {
	Load(ctx context.Context, id shared.FeatureID) (*feature.Feature, error)
	Save(ctx context.Context, a *feature.Feature) (Cursor, error)
}

type IncidentAccessRepository interface {
	Load(ctx context.Context, id shared.IncidentID) (*access.IncidentAccess, error)
	Save(ctx context.Context, a *access.IncidentAccess) (Cursor, error)
}

type AccessGroupRepository interface {
	Load(ctx context.Context, id uuid.UUID) (*access.AccessGroup, error)
	Save(ctx context.Context, a *access.AccessGroup) (Cursor, error)
}

type GlobalAccessRepository interface {
	Load(ctx context.Context) (*access.GlobalAccess, error)
	Save(ctx context.Context, a *access.GlobalAccess) (Cursor, error)
}

// MessageCounter assigns the next sequential message number for an incident.
// The counter row is locked for the duration of the calling transaction.
type MessageCounter interface {
	Next(ctx context.Context, incidentID shared.IncidentID) (int, error)

	// Seed raises the counter so that the next number is last+1. It never lowers it. Used
	// after copying an incident whose messages already carry numbers up to last.
	Seed(ctx context.Context, incidentID shared.IncidentID, last int) error
}

// SchadenplatzRepository loads and saves the Schadenplatz aggregate.
type SchadenplatzRepository interface {
	Load(ctx context.Context, id shared.SchadenplatzID) (*schadenplatz.Schadenplatz, error)
	Save(ctx context.Context, a *schadenplatz.Schadenplatz) (Cursor, error)
}

// ResourceRepository loads and saves the Resource aggregate.
type ResourceRepository interface {
	Load(ctx context.Context, id shared.ResourceID) (*resource.Resource, error)
	Save(ctx context.Context, a *resource.Resource) (Cursor, error)
}

// IncidentHierarchyGuard serializes hierarchy invariant checks and writes, and
// answers hierarchy questions from the write-side source of truth.
type IncidentHierarchyGuard interface {
	// LockForUpdate must be held from before validation until the hierarchy write
	// is saved, so cross-aggregate invariants cannot race on different streams.
	LockForUpdate(ctx context.Context) (release func(), err error)
	HasChildren(ctx context.Context, incidentID shared.IncidentID) (bool, error)
}

// UserRepository persists authenticated user profiles.
// Users are not event-sourced — the table is a plain upsert target keyed on sub.
type UserRepository interface {
	Upsert(ctx context.Context, sub, email, name string) error
}

type FirstUserRepository interface {
	UserRepository
	UpsertAndReportFirst(ctx context.Context, sub, email, name string) (bool, error)
}

// IncidentTransferRepository loads and saves the IncidentTransfer audit aggregate.
type IncidentTransferRepository interface {
	// Load returns shared.ErrNotFound while the incident has never been exported or imported.
	Load(ctx context.Context, incidentID shared.IncidentID) (*transfer.IncidentTransfer, error)
	Save(ctx context.Context, a *transfer.IncidentTransfer) (Cursor, error)
}

// TourCompletion is the newest version of a tour of the UI that a user has completed.
type TourCompletion struct {
	TourID      string
	Version     int
	CompletedAt time.Time
}

// TourCompletionRepository persists which tours of the UI each user has completed.
// Like users, completions are not event-sourced — the table is keyed on sub and tour.
type TourCompletionRepository interface {
	// ListTourCompletions returns the tours the user has completed, ordered by tour ID.
	ListTourCompletions(ctx context.Context, sub string) ([]TourCompletion, error)
	// SaveTourCompletion records that the user completed the given version of a tour at the given time.
	// A tour keeps the newest version completed and when it was first completed: completing the same
	// or an older version again changes nothing.
	SaveTourCompletion(ctx context.Context, sub, tourID string, version int, at time.Time) error
}
