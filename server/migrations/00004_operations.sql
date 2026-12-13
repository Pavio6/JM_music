-- +goose Up
ALTER TABLE accounts ADD session_epoch BIGINT NOT NULL DEFAULT 0, ADD read_only BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE assets ADD retry_from INT NOT NULL DEFAULT 0;
ALTER TABLE songs ADD released_at DATETIME(6) NULL;
UPDATE songs SET released_at=created_at WHERE status='published';
-- +goose Down
ALTER TABLE songs DROP COLUMN released_at;
ALTER TABLE assets DROP COLUMN retry_from;
ALTER TABLE accounts DROP COLUMN session_epoch,DROP COLUMN read_only;
