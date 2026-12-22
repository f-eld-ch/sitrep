-- +goose Up
-- A projection that has to be rebuilt although its handler version did not change: retention archived
-- incidents and the rebuild that follows has not completed yet. The flag is stored before the archive and
-- cleared by the rebuild that finishes, so a process that stops or a rebuild that fails in between makes the
-- next start rebuild again. Same column as Postgres (00032_projection_rebuild_required.sql).
ALTER TABLE eventsourcing_projection_checkpoint
    ADD COLUMN rebuild_required INTEGER NOT NULL DEFAULT 0 CHECK (rebuild_required IN (0, 1));

-- +goose Down
ALTER TABLE eventsourcing_projection_checkpoint DROP COLUMN rebuild_required;
