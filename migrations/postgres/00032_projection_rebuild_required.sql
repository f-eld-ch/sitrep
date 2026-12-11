-- +goose Up
-- A projection that has to be rebuilt although its handler version did not change (retention archived
-- incidents, but the event order did not allow the rebuild yet). The stored version stays the last built one,
-- so a replica running older code still sees that the projection is ahead of it and yields instead of
-- rebuilding it backwards; the flag makes any replica of this or a newer build rebuild as soon as it may.
--
-- Postgres only: the SQLite projector reads every event it wrote and has no event order check that could
-- refuse a rebuild. A deliberate exception to the parity of the two migration sets, see AGENTS.md.
ALTER TABLE eventsourcing.projection_checkpoint
    ADD COLUMN rebuild_required boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE eventsourcing.projection_checkpoint DROP COLUMN IF EXISTS rebuild_required;
