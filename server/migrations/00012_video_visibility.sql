-- +goose Up
ALTER TABLE songs ADD video_visible BOOLEAN NOT NULL DEFAULT TRUE;
-- +goose Down
-- Dropping this flag must not republish a withdrawn video.
UPDATE songs SET status='draft' WHERE NOT video_visible AND status='published';
ALTER TABLE songs DROP COLUMN video_visible;
