-- +goose Up
CREATE TABLE placements (
 song_id CHAR(32) PRIMARY KEY, label VARCHAR(60) NOT NULL, starts_at BIGINT NOT NULL, ends_at BIGINT NOT NULL, priority INT NOT NULL,
 FOREIGN KEY(song_id) REFERENCES songs(id), INDEX(priority,starts_at,ends_at)
);
CREATE TABLE blocked_terms (id CHAR(32) PRIMARY KEY, term VARCHAR(120) NOT NULL UNIQUE);
-- +goose Down
DROP TABLE blocked_terms,placements;
