// Package sqlite implements outbound.TourCompletionRepository against the SQLite
// user_tour_completions table. Completions are not event-sourced — the table is keyed
// on sub and tour.
package sqlite

import (
	"context"
	"database/sql"
	"time"

	sqlite "github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.TourCompletionRepository = (*Repository)(nil)

// Repository implements outbound.TourCompletionRepository against the SQLite
// user_tour_completions table. Reads go through the read handle, writes through the
// single-connection write handle.
type Repository struct {
	read  *sql.DB
	write *sql.DB
}

// NewRepository returns a repository on the SQLite read and write handles.
func NewRepository(read, write *sql.DB) *Repository {
	return &Repository{read: read, write: write}
}

// ListTourCompletions returns the tours the user has completed, ordered by tour ID.
func (r *Repository) ListTourCompletions(ctx context.Context, sub string) ([]outbound.TourCompletion, error) {
	rows, err := r.read.QueryContext(ctx, `
		SELECT tour_id, version, completed_at
		FROM user_tour_completions
		WHERE sub = ?
		ORDER BY tour_id`,
		sub)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	completions := []outbound.TourCompletion{}

	for rows.Next() {
		var (
			c           outbound.TourCompletion
			completedAt sqlite.Time
		)
		if err := rows.Scan(&c.TourID, &c.Version, &completedAt); err != nil {
			return nil, err
		}

		c.CompletedAt = completedAt.V
		completions = append(completions, c)
	}

	return completions, rows.Err()
}

// SaveTourCompletion records a completed tour. Only a newer version replaces the recorded one.
func (r *Repository) SaveTourCompletion(ctx context.Context, sub, tourID string, version int, at time.Time) error {
	_, err := r.write.ExecContext(ctx, `
		INSERT INTO user_tour_completions (sub, tour_id, version, completed_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (sub, tour_id)
		DO UPDATE SET version = excluded.version, completed_at = excluded.completed_at
		WHERE excluded.version > user_tour_completions.version`,
		sub, tourID, version, sqlite.FormatTime(at))

	return err
}
