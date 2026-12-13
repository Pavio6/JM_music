// Package playback stores ordered, versioned playback snapshots.
package playback

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"

	"github.com/Pavio6/JM_music/server/internal/platform"
)

// Queue uses a position in this exact version because a song can occur more than once.
type Queue struct {
	IDs              []string
	Current, Version int
	Mode             string
}

// Service serializes updates with a version check rather than last-writer-wins.
type Service struct{ DB *sql.DB }

// Get returns an empty snapshot for a new listener.
func (s Service) Get(ctx context.Context, user string) (Queue, error) {
	var data []byte
	var q Queue
	err := s.DB.QueryRowContext(ctx, "SELECT snapshot FROM play_queues WHERE user_id=?", user).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Queue{IDs: []string{}, Mode: "sequence"}, nil
	}
	if err != nil {
		return q, err
	}
	err = json.Unmarshal(data, &q)
	return q, err
}

func (q Queue) valid() bool {
	// The incremented version must fit the signed INT column.
	return q.IDs != nil && len(q.IDs) <= 100 && q.Current >= 0 && q.Current < max(1, len(q.IDs)) &&
		q.Version >= 0 && q.Version < math.MaxInt32 && (q.Mode == "sequence" || q.Mode == "single" || q.Mode == "shuffle")
}

// Save rejects unavailable songs and stale writes, including concurrent first saves.
func (s Service) Save(ctx context.Context, user string, q Queue) (Queue, error) {
	if !q.valid() {
		return q, platform.ErrInvalid
	}
	q.Version++
	data, e := json.Marshal(q)
	if e != nil {
		return q, e
	}
	// MySQL treats []byte parameters as binary rather than UTF-8 JSON.
	snapshot := string(data)
	var unavailable int
	e = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM JSON_TABLE(CAST(? AS JSON), '$.IDs[*]' COLUMNS(song_id VARCHAR(128) PATH '$')) items LEFT JOIN songs s ON s.id=CAST(items.song_id AS BINARY) AND s.status='published' WHERE s.id IS NULL`, snapshot).Scan(&unavailable)
	if e != nil {
		return q, e
	}
	if unavailable > 0 {
		return q, platform.ErrInvalid
	}
	if q.Version == 1 {
		_, e = s.DB.ExecContext(ctx, "INSERT INTO play_queues(user_id,version,snapshot) VALUES (?,1,?)", user, snapshot)
		return q, e
	}
	res, e := s.DB.ExecContext(ctx, "UPDATE play_queues SET version=?,snapshot=? WHERE user_id=? AND version=?", q.Version, snapshot, user, q.Version-1)
	if e != nil {
		return q, e
	}
	n, e := res.RowsAffected()
	if n != 1 {
		return q, platform.ErrConflict
	}
	return q, e
}
