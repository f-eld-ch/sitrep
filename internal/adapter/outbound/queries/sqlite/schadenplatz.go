package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	sqliteh "github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

func (q *Queries) GetSchadenplatz(ctx context.Context, id uuid.UUID) (*outbound.SchadenplatzRM, error) {
	row := q.db.QueryRowContext(ctx, `
		SELECT id, incident_id, name, is_default, geojson,
		       vermisste, tote, verletzte, obdachlose, eingeschlossene,
		       is_merged, merged_into, created_at, updated_at
		FROM readmodel_schadenplatz
		WHERE id = ?`, id.String())

	rm, err := scanSchadenplatz(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, shared.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	// A Schadenplatz of an incident the caller cannot read looks like a missing one.
	if !q.canRead(ctx, rm.IncidentID) {
		return nil, shared.ErrNotFound
	}

	return rm, nil
}

func (q *Queries) ListSchadenplaetze(ctx context.Context, incidentID uuid.UUID) ([]*outbound.SchadenplatzRM, error) {
	rows, err := q.db.QueryContext(ctx, `
		SELECT id, incident_id, name, is_default, geojson,
		       vermisste, tote, verletzte, obdachlose, eingeschlossene,
		       is_merged, merged_into, created_at, updated_at
		FROM readmodel_schadenplatz
		WHERE incident_id = ? AND is_merged = 0
		ORDER BY is_default DESC, name ASC`, incidentID.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []*outbound.SchadenplatzRM

	for rows.Next() {
		rm, err := scanSchadenplatz(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, rm)
	}

	return out, rows.Err()
}

func (q *Queries) ListAllSchadenplaetze(ctx context.Context, incidentID uuid.UUID) ([]*outbound.SchadenplatzRM, error) {
	rows, err := q.db.QueryContext(ctx, `
		SELECT id, incident_id, name, is_default, geojson,
		       vermisste, tote, verletzte, obdachlose, eingeschlossene,
		       is_merged, merged_into, created_at, updated_at
		FROM readmodel_schadenplatz
		WHERE incident_id = ?
		ORDER BY is_default DESC, name ASC`, incidentID.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []*outbound.SchadenplatzRM

	for rows.Next() {
		rm, err := scanSchadenplatz(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, rm)
	}

	return out, rows.Err()
}

func (q *Queries) ListMessageCasualties(
	ctx context.Context,
	messageID uuid.UUID,
) ([]*outbound.MessageCasualtyRM, error) {
	rows, err := q.db.QueryContext(ctx, `
		SELECT message_id, schadenplatz_id, vermisste, tote, verletzte, obdachlose, eingeschlossene
		FROM readmodel_message_casualties
		WHERE message_id = ?`, messageID.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []*outbound.MessageCasualtyRM

	for rows.Next() {
		var (
			rm     outbound.MessageCasualtyRM
			msgStr string
			spStr  string
		)
		if err := rows.Scan(
			&msgStr,
			&spStr,
			&rm.Vermisste,
			&rm.Tote,
			&rm.Verletzte,
			&rm.Obdachlose,
			&rm.Eingeschlossene,
		); err != nil {
			return nil, err
		}

		rm.MessageID, _ = uuid.Parse(msgStr)
		rm.SchadenplatzID, _ = uuid.Parse(spStr)
		out = append(out, &rm)
	}

	return out, rows.Err()
}

func (q *Queries) HasCasualtyRecords(ctx context.Context, incidentID uuid.UUID) (bool, error) {
	var found bool

	// The non-zero predicate must stay identical to the partial index
	// idx_readmodel_message_casualties_schadenplatz_nonzero (migration 00015), or it is not used.
	err := q.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM readmodel_message_casualties mc
			JOIN readmodel_schadenplatz sp ON sp.id = mc.schadenplatz_id
			WHERE sp.incident_id = ?
			  AND (mc.vermisste <> 0 OR mc.tote <> 0 OR mc.verletzte <> 0
			       OR mc.obdachlose <> 0 OR mc.eingeschlossene <> 0)
		)`, incidentID.String()).Scan(&found)

	return found, err
}

func scanSchadenplatz(s incidentScanner) (*outbound.SchadenplatzRM, error) {
	var (
		rm            outbound.SchadenplatzRM
		idStr         string
		incidentIDStr string
		geojson       sql.NullString
		mergedIntoStr sql.NullString
		isMergedInt   int
		isDefaultInt  int
		createdAt     sqliteh.Time
		updatedAt     sqliteh.Time
	)

	if err := s.Scan(
		&idStr, &incidentIDStr, &rm.Name, &isDefaultInt, &geojson,
		&rm.Casualties.Vermisste, &rm.Casualties.Tote, &rm.Casualties.Verletzte,
		&rm.Casualties.Obdachlose, &rm.Casualties.Eingeschlossene,
		&isMergedInt, &mergedIntoStr, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	incidentID, err := uuid.Parse(incidentIDStr)
	if err != nil {
		return nil, err
	}

	rm.ID = id
	rm.IncidentID = incidentID
	rm.IsDefault = isDefaultInt != 0
	rm.IsMerged = isMergedInt != 0

	if geojson.Valid && geojson.String != "" {
		rm.GeoJSON = []byte(geojson.String)
	}

	if mergedIntoStr.Valid && mergedIntoStr.String != "" {
		mid, err := uuid.Parse(mergedIntoStr.String)
		if err != nil {
			return nil, err
		}

		rm.MergedInto = &mid
	}

	rm.CreatedAt = createdAt.V
	rm.UpdatedAt = updatedAt.V

	return &rm, nil
}
