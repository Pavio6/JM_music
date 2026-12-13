-- +goose Up
CREATE TABLE inbox_uploads (
 object_key VARCHAR(150) PRIMARY KEY,
 discard BOOLEAN NOT NULL DEFAULT FALSE,
 retry_at DATETIME(6) NOT NULL,
 INDEX(retry_at)
);
-- +goose Down
DROP TABLE inbox_uploads;
