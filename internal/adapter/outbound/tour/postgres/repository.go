// Package postgres implements the outbound.TourCompletionRepository port against the
// public.user_tour_completions table. Completions are not event-sourced — the table is
// keyed on the OIDC subject claim and the tour.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// Compile-time assertion.
var _ outbound.TourCompletionRepository = (*Repository)(nil)

// Repository implements outbound.TourCompletionRepository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a repository on the Postgres pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ListTourCompletions returns the tours the user has completed, ordered by tour ID.
func (r *Repository) ListTourCompletions(ctx context.Context, sub string) ([]outbound.TourCompletion, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tour_id, version, completed_at
		 FROM user_tour_completions
		 WHERE sub = $1
		 ORDER BY tour_id`,
		sub)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	completions := []outbound.TourCompletion{}

	for rows.Next() {
		var c outbound.TourCompletion
		if err := rows.Scan(&c.TourID, &c.Version, &c.CompletedAt); err != nil {
			return nil, err
		}

		completions = append(completions, c)
	}

	return completions, rows.Err()
}

// SaveTourCompletion records a completed tour. Only a newer version replaces the recorded one.
func (r *Repository) SaveTourCompletion(ctx context.Context, sub, tourID string, version int, at time.Time) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_tour_completions (sub, tour_id, version, completed_at)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (sub, tour_id)
		 DO UPDATE SET version = EXCLUDED.version, completed_at = EXCLUDED.completed_at
		 WHERE EXCLUDED.version > user_tour_completions.version`,
		sub, tourID, version, at)

	return err
}
