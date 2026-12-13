-- +goose Up
ALTER TABLE accounts ADD show_followers BOOLEAN NOT NULL DEFAULT FALSE, ADD show_following BOOLEAN NOT NULL DEFAULT FALSE, ADD show_playlists BOOLEAN NOT NULL DEFAULT FALSE;
-- +goose Down
ALTER TABLE accounts DROP COLUMN show_followers, DROP COLUMN show_following, DROP COLUMN show_playlists;
