-- +goose Up
-- The tours of the UI a user has completed: one row per user and tour, with the newest version of the
-- tour completed, so a tour is shown once and again when a newer version of it comes out.
-- Keyed on the OIDC subject, with a foreign key to users: a user's completions go with the user.
-- With --insecure-local-auth the server writes the local user into users at startup.
CREATE TABLE user_tour_completions (
    sub          TEXT    NOT NULL REFERENCES users (sub) ON DELETE CASCADE,
    tour_id      TEXT    NOT NULL CHECK (tour_id <> ''),
    version      INTEGER NOT NULL CHECK (version >= 1),
    completed_at TEXT    NOT NULL,
    PRIMARY KEY (sub, tour_id)
) STRICT;

-- +goose Down
DROP TABLE IF EXISTS user_tour_completions;
