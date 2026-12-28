// Package sqlite stores the private signing keys of this server in the instance_key table.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sqlitex "github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.InstanceKeyRepository = (*Repository)(nil)

// Repository implements outbound.InstanceKeyRepository.
type Repository struct{ write *sql.DB }

func NewRepository(write *sql.DB) *Repository { return &Repository{write: write} }

// Active implements outbound.InstanceKeyRepository.
func (r *Repository) Active(ctx context.Context) (outbound.InstanceKey, error) {
	var (
		k       outbound.InstanceKey
		created string
	)

	err := r.write.QueryRowContext(ctx,
		`SELECT key_id, private_key, created_at FROM instance_key WHERE retired_at IS NULL`,
	).Scan(&k.KeyID, &k.PrivateKey, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return outbound.InstanceKey{}, shared.ErrNotFound
	}

	if err != nil {
		return outbound.InstanceKey{}, fmt.Errorf("instance key: load active: %w", err)
	}

	if k.CreatedAt, err = sqlitex.ParseTime(created); err != nil {
		return outbound.InstanceKey{}, fmt.Errorf("instance key: created_at: %w", err)
	}

	return k, nil
}

// Insert implements outbound.InstanceKeyRepository.
func (r *Repository) Insert(ctx context.Context, k outbound.InstanceKey) error {
	var retired *string

	if k.RetiredAt != nil {
		s := sqlitex.FormatTime(*k.RetiredAt)
		retired = &s
	}

	_, err := r.write.ExecContext(ctx,
		`INSERT INTO instance_key (key_id, private_key, created_at, retired_at) VALUES (?, ?, ?, ?)`,
		k.KeyID, k.PrivateKey, sqlitex.FormatTime(k.CreatedAt), retired)
	if err != nil && isUnique(err) {
		return shared.ErrConflict
	}

	if err != nil {
		return fmt.Errorf("instance key: insert: %w", err)
	}

	return nil
}

func isUnique(err error) bool {
	type coded interface{ Code() int }

	var c coded
	if errors.As(err, &c) {
		code := c.Code()

		return code == 1555 || code == 2067
	}

	return false
}

// Reseal implements outbound.InstanceKeyRepository.
func (r *Repository) Reseal(ctx context.Context, keyID string, privateKey []byte) error {
	if _, err := r.write.ExecContext(
		ctx,
		`UPDATE instance_key SET private_key = ? WHERE key_id = ?`,
		privateKey,
		keyID,
	); err != nil {
		return fmt.Errorf("instance key: reseal: %w", err)
	}

	return nil
}
