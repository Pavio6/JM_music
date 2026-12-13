-- +goose Up
CREATE TABLE playlists (
 id CHAR(32) PRIMARY KEY, owner_id CHAR(32) NOT NULL, name VARCHAR(120) NOT NULL,
 version INT NOT NULL, shared BOOLEAN NOT NULL DEFAULT FALSE,
 updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 FOREIGN KEY (owner_id) REFERENCES accounts(id), INDEX(owner_id,updated_at), INDEX(shared,updated_at)
);
CREATE TABLE playlist_items (
 playlist_id CHAR(32) NOT NULL, position INT NOT NULL, song_id CHAR(32) NOT NULL,
 PRIMARY KEY(playlist_id,position), FOREIGN KEY (playlist_id) REFERENCES playlists(id) ON DELETE CASCADE,
 FOREIGN KEY (song_id) REFERENCES songs(id)
);
CREATE TABLE favorites (
 user_id CHAR(32) NOT NULL, kind VARCHAR(12) NOT NULL, target_id CHAR(32) NOT NULL,
 created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
 PRIMARY KEY(user_id,kind,target_id), FOREIGN KEY(user_id) REFERENCES accounts(id)
);
CREATE TABLE listens (
 user_id CHAR(32) NOT NULL, event_id CHAR(32) NOT NULL, song_id CHAR(32) NOT NULL,
 elapsed_ms INT NOT NULL, credited BOOLEAN NOT NULL, started_at DATETIME(6) NOT NULL,
 PRIMARY KEY(user_id,event_id), FOREIGN KEY(user_id) REFERENCES accounts(id), FOREIGN KEY(song_id) REFERENCES songs(id),
 INDEX(song_id,credited,started_at), INDEX(user_id,started_at)
);
-- +goose Down
DROP TABLE listens, favorites, playlist_items, playlists;
