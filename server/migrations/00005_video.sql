-- +goose Up
ALTER TABLE songs ADD video_id CHAR(32) NULL, ADD downloadable BOOLEAN NOT NULL DEFAULT FALSE, ADD CONSTRAINT song_video FOREIGN KEY(video_id) REFERENCES assets(id);
-- +goose Down
ALTER TABLE songs DROP FOREIGN KEY song_video, DROP COLUMN video_id, DROP COLUMN downloadable;
