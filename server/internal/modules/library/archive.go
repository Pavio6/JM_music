package library

import (
	"context"
	"database/sql"
	"errors"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"log/slog"
	"time"
)

func (s Service) Start(ctx context.Context, user, event, kind, target string) error {
	if !validID.MatchString(target) || !validID.MatchString(event) {
		return platform.ErrInvalid
	}
	var check string
	args := []any{target}
	switch kind {
	case "video":
		check = `SELECT id FROM songs WHERE id=? AND video_id IS NOT NULL AND video_visible AND status='published' FOR SHARE`
	case "playlist":
		check = `SELECT p.id FROM playlists p JOIN playlist_items i ON i.playlist_id=p.id JOIN songs s ON s.id=i.song_id WHERE p.id=? AND (p.owner_id=? OR p.shared) AND s.status='published' LIMIT 1 FOR SHARE`
		args = append(args, user)
	default:
		return platform.ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var found string
	if e = tx.QueryRowContext(ctx, check, args...).Scan(&found); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO media_plays VALUES(?,?,?,?,UTC_TIMESTAMP(6)) ON DUPLICATE KEY UPDATE event_id=event_id`, user, event, kind, target); e != nil {
		return e
	}
	var storedKind, storedID string
	if e = tx.QueryRowContext(ctx, `SELECT kind,target_id FROM media_plays WHERE user_id=? AND event_id=?`, user, event).Scan(&storedKind, &storedID); e != nil {
		return e
	}
	if storedKind != kind || storedID != target {
		return platform.ErrConflict
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO pending_days SELECT DATE(started_at) FROM media_plays WHERE user_id=? AND event_id=? ON DUPLICATE KEY UPDATE play_day=play_day`, user, event); e != nil {
		return e
	}
	return tx.Commit()
}

// Lock the day, not the raw events. Concurrent writers requeue after commit.
func Archive(ctx context.Context, db interface {
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
}) error {
	tx, e := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var day time.Time
	if e = tx.QueryRowContext(ctx, `SELECT play_day FROM pending_days ORDER BY play_day LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&day); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `DELETE FROM daily_plays WHERE play_day=?`, day); e != nil {
		return e
	}
	end := day.AddDate(0, 0, 1)
	if _, e = tx.ExecContext(ctx, `INSERT INTO daily_plays SELECT ?,'song',song_id,COUNT(*) FROM listens WHERE credited AND started_at>=? AND started_at<? GROUP BY song_id UNION ALL SELECT ?,kind,target_id,COUNT(*) FROM media_plays WHERE started_at>=? AND started_at<? GROUP BY kind,target_id`, day, day, end, day, day, end); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `DELETE FROM pending_days WHERE play_day=?`, day); e != nil {
		return e
	}
	return tx.Commit()
}
func (s Service) RunArchive(ctx context.Context) {
	for ctx.Err() == nil {
		job, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := Archive(job, s.DB)
		cancel()
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			slog.Error("play archive failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}
