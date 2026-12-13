-- +goose Up
CREATE TABLE taxonomy (
 id CHAR(32) PRIMARY KEY, kind VARCHAR(16) NOT NULL, name VARCHAR(120) NOT NULL,
 UNIQUE(kind,name)
);
ALTER TABLE playlists ADD category CHAR(32), ADD CONSTRAINT fk_category FOREIGN KEY(category) REFERENCES taxonomy(id);
-- +goose Down
ALTER TABLE playlists DROP FOREIGN KEY fk_category, DROP COLUMN category;
DROP TABLE taxonomy;
