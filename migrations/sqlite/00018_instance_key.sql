-- +goose Up
-- The private signing keys of this server. Plain table, not events: a private key must be
-- destroyable once rotated. private_key is sealed (AES-GCM when an encryption key is configured).
-- The unique index allows a single active key.
CREATE TABLE instance_key (
    key_id      TEXT NOT NULL PRIMARY KEY,
    private_key BLOB NOT NULL,
    created_at  TEXT NOT NULL,
    retired_at  TEXT
) STRICT;

CREATE UNIQUE INDEX instance_key_one_active ON instance_key ((retired_at IS NULL)) WHERE retired_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS instance_key;
