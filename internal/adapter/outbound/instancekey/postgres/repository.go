// Package postgres stores the private signing keys of this server in the instance_key table.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.InstanceKeyRepository = (*Repository)(nil)

// Repository implements outbound.InstanceKeyRepository.
type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// Active implements outbound.InstanceKeyRepository.
func (r *Repository) Active(ctx context.Context) (outbound.InstanceKey, error) {
	var k outbound.InstanceKey

	err := r.pool.QueryRow(ctx,
		`SELECT key_id, private_key, created_at FROM instance_key WHERE retired_at IS NULL`,
	).Scan(&k.KeyID, &k.PrivateKey, &k.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return outbound.InstanceKey{}, shared.ErrNotFound
	}

	if err != nil {
		return outbound.InstanceKey{}, fmt.Errorf("instance key: load active: %w", err)
	}

	return k, nil
}

// Insert implements outbound.InstanceKeyRepository.
func (r *Repository) Insert(ctx context.Context, k outbound.InstanceKey) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO instance_key (key_id, private_key, created_at, retired_at) VALUES ($1, $2, $3, $4)`,
		k.KeyID, k.PrivateKey, k.CreatedAt, k.RetiredAt)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return shared.ErrConflict
	}

	if err != nil {
		return fmt.Errorf("instance key: insert: %w", err)
	}

	return nil
}

// Reseal implements outbound.InstanceKeyRepository.
func (r *Repository) Reseal(ctx context.Context, keyID string, privateKey []byte) error {
	if _, err := r.pool.Exec(
		ctx,
		`UPDATE instance_key SET private_key = $1 WHERE key_id = $2`,
		privateKey,
		keyID,
	); err != nil {
		return fmt.Errorf("instance key: reseal: %w", err)
	}

	return nil
}
