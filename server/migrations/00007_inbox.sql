-- +goose Up
ALTER TABLE messages ADD picture_key VARCHAR(150) NULL, ADD picture_bytes INT NOT NULL DEFAULT 0, ADD digest CHAR(64) NOT NULL DEFAULT '';
CREATE TABLE inbox_clocks (owner_id CHAR(32) PRIMARY KEY, revision BIGINT NOT NULL, FOREIGN KEY(owner_id) REFERENCES accounts(id));
CREATE TABLE inbox_events (owner_id CHAR(32) NOT NULL,revision BIGINT NOT NULL,kind VARCHAR(12) NOT NULL,PRIMARY KEY(owner_id,revision),FOREIGN KEY(owner_id) REFERENCES accounts(id));
-- +goose Down
DROP TABLE inbox_events,inbox_clocks;
ALTER TABLE messages DROP COLUMN picture_key, DROP COLUMN picture_bytes, DROP COLUMN digest;
