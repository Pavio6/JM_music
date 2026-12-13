-- +goose Up
CREATE TABLE accounts (
  id CHAR(32) PRIMARY KEY, role VARCHAR(16) NOT NULL, name VARCHAR(64) NOT NULL,
  password_hash VARBINARY(100) NOT NULL, enabled BOOLEAN NOT NULL DEFAULT TRUE,
  UNIQUE KEY account_name (role, name)
);
CREATE TABLE artists (id CHAR(32) PRIMARY KEY, name VARCHAR(120) NOT NULL UNIQUE);
CREATE TABLE albums (
  id CHAR(32) PRIMARY KEY, artist_id CHAR(32) NOT NULL, name VARCHAR(120) NOT NULL,
  FOREIGN KEY (artist_id) REFERENCES artists(id), UNIQUE KEY artist_album (artist_id, name)
);
CREATE TABLE assets (
  id CHAR(32) PRIMARY KEY, owner_id CHAR(32) NOT NULL, kind VARCHAR(16) NOT NULL,
  size_bytes BIGINT NOT NULL, object_key VARCHAR(150) NOT NULL DEFAULT '',
  mime VARCHAR(80) NOT NULL DEFAULT '', duration_ms INT NOT NULL DEFAULT 0,
  status VARCHAR(16) NOT NULL DEFAULT 'pending', attempt INT NOT NULL DEFAULT 0,
  available_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  FOREIGN KEY (owner_id) REFERENCES accounts(id), INDEX work (status, available_at)
);
CREATE TABLE songs (
  id CHAR(32) PRIMARY KEY, name VARCHAR(120) NOT NULL, album_id CHAR(32) NOT NULL,
  owner_id CHAR(32) NOT NULL, audio_id CHAR(32) NOT NULL UNIQUE, cover_id CHAR(32) NOT NULL,
  lyrics_id CHAR(32), status VARCHAR(16) NOT NULL DEFAULT 'draft',
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  FOREIGN KEY (album_id) REFERENCES albums(id), FOREIGN KEY (owner_id) REFERENCES accounts(id),
  FOREIGN KEY (audio_id) REFERENCES assets(id), FOREIGN KEY (cover_id) REFERENCES assets(id),
  FOREIGN KEY (lyrics_id) REFERENCES assets(id), INDEX recent (status,created_at,id)
);
CREATE TABLE play_queues (
  user_id CHAR(32) PRIMARY KEY, version INT NOT NULL, snapshot JSON NOT NULL,
  FOREIGN KEY (user_id) REFERENCES accounts(id)
);
CREATE TABLE audit_log (
  id BIGINT PRIMARY KEY AUTO_INCREMENT, actor CHAR(32) NOT NULL, action VARCHAR(40) NOT NULL,
  target CHAR(32) NOT NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose Down
DROP TABLE audit_log, play_queues, songs, assets, albums, artists, accounts;
