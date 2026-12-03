package outbound

import (
	"context"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
)

// IncidentRetention finds incidents subject to retention and archives all live
// event-store data belonging to one incident within the caller's transaction.
type IncidentRetention interface {
	OpenBefore(ctx context.Context, before time.Time, limit int) ([]shared.IncidentID, error)
	ArchiveBefore(ctx context.Context, closedBefore, deletedBefore time.Time, limit int) ([]shared.IncidentID, error)
	Archive(ctx context.Context, incidentID shared.IncidentID, archivedAt time.Time) error
}

// UnfinishedImport is an import that began writing an incident and never finished it. The incident
// is hidden from everyone until the import finishes, so what such an import left behind is
// invisible, takes up space, and can be removed.
type UnfinishedImport struct {
	IncidentID shared.IncidentID
	ImportID   string
	// Discarded is true when an administrator gave the import up.
	Discarded bool
}

// UnfinishedImportFinder finds what unfinished imports left behind, from the audit streams of the
// event store, so it works even when the staged file and the manifest of the import are gone.
type UnfinishedImportFinder interface {
	// UnfinishedImports returns the imports that were started before startedBefore and have not
	// finished, and all that were discarded whenever they started. A zero startedBefore returns only
	// the discarded ones.
	UnfinishedImports(ctx context.Context, startedBefore time.Time, limit int) ([]UnfinishedImport, error)
}
