-- +goose Up
ALTER TABLE accounts ADD avatar_key VARCHAR(150) NULL, ADD avatar_bytes INT NOT NULL DEFAULT 0;
-- +goose Down
ALTER TABLE accounts DROP COLUMN avatar_key, DROP COLUMN avatar_bytes;
