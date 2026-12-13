-- +goose Up
CREATE TABLE media_plays (
 user_id CHAR(32) NOT NULL, event_id CHAR(32) NOT NULL, kind VARCHAR(12) NOT NULL,
 target_id CHAR(32) NOT NULL, started_at DATETIME(6) NOT NULL,
 PRIMARY KEY(user_id,event_id), INDEX(started_at,kind,target_id),
 FOREIGN KEY(user_id) REFERENCES accounts(id)
);
CREATE TABLE pending_days (play_day DATE PRIMARY KEY);
CREATE TABLE daily_plays (
 play_day DATE NOT NULL, kind VARCHAR(12) NOT NULL, target_id CHAR(32) NOT NULL, plays BIGINT NOT NULL,
 PRIMARY KEY(play_day,kind,target_id)
);
INSERT INTO pending_days SELECT DISTINCT DATE(started_at) FROM listens WHERE credited;
-- +goose Down
DROP TABLE daily_plays,pending_days,media_plays;
