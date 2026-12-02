-- +goose Up
-- The private signing keys of this server. Plain table, not events: a private key must be
-- destroyable once rotated. private_key is sealed (AES-GCM when an encryption key is configured).
-- The unique index allows a single active key, which is how servers that start at once agree.
CREATE TABLE IF NOT EXISTS instance_key (
    key_id      text PRIMARY KEY,
    private_key bytea NOT NULL,
    created_at  timestamptz NOT NULL,
    retired_at  timestamptz
);

CREATE UNIQUE INDEX IF NOT EXISTS instance_key_one_active ON instance_key ((retired_at IS NULL)) WHERE retired_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS instance_key;
