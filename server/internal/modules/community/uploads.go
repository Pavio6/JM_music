package community

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"
	"time"

	"github.com/Pavio6/JM_music/server/internal/platform"
)

func (s Service) discardUpload(ctx context.Context, path string) error {
	suffix, ok := strings.CutPrefix(path, "inbox/")
	if !ok || !key.MatchString(suffix) {
		return platform.ErrInvalid
	}
	// This autocommit claim contends with attachment on the same row. Only the winner may proceed.
	r, err := s.DB.ExecContext(ctx, `UPDATE inbox_uploads SET discard=TRUE,retry_at=UTC_TIMESTAMP(6)+INTERVAL 5 MINUTE WHERE object_key=? AND retry_at<=UTC_TIMESTAMP(6)`, path)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return err
	}
	if err = s.Objects.Delete(ctx, path); err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `DELETE FROM inbox_uploads WHERE object_key=? AND discard`, path)
	return err
}

func (s Service) RunUploadCleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		job, cancel := context.WithTimeout(ctx, 30*time.Second)
		for job.Err() == nil {
			var path string
			err := s.DB.QueryRowContext(job, `SELECT object_key FROM inbox_uploads WHERE retry_at<=UTC_TIMESTAMP(6) ORDER BY retry_at LIMIT 1`).Scan(&path)
			if err == sql.ErrNoRows {
				break
			}
			if err == nil {
				err = s.discardUpload(job, path)
			}
			if err != nil {
				slog.Error("inbox upload cleanup failed")
				break
			}
		}
		cancel()
	}
}
