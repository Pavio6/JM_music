-- +goose Up
CREATE TABLE listen_days (
 user_id CHAR(32) NOT NULL, play_day DATE NOT NULL, event_id CHAR(32) NOT NULL,
 elapsed_ms INT NOT NULL, PRIMARY KEY(user_id,play_day,event_id),
 FOREIGN KEY(user_id,event_id) REFERENCES listens(user_id,event_id) ON DELETE CASCADE
);
-- Historical heartbeats were not retained. Preserve the original totals rather than inventing a split.
INSERT INTO listen_days(user_id,play_day,event_id,elapsed_ms)
 SELECT user_id,DATE(started_at),event_id,elapsed_ms FROM listens;
-- +goose Down
DROP TABLE listen_days;
