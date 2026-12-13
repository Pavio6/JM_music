package community

import (
	"context"
	"database/sql"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"sort"
)

type Event struct {
	Revision int64
	Kind     string
}

// A global auto-increment can commit out of order. Serialize each inbox and lock pairs consistently.
func commitEvents(ctx context.Context, tx *sql.Tx, kind string, users ...string) error {
	sort.Strings(users)
	for _, user := range users {
		if _, e := tx.ExecContext(ctx, `INSERT INTO inbox_clocks(owner_id,revision) VALUES(?,1) ON DUPLICATE KEY UPDATE revision=revision+1`, user); e != nil {
			return e
		}
		if _, e := tx.ExecContext(ctx, `INSERT INTO inbox_events(owner_id,revision,kind) SELECT owner_id,revision,? FROM inbox_clocks WHERE owner_id=?`, kind, user); e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s Service) Changes(ctx context.Context, user string, after int64) ([]Event, error) {
	if after < 0 {
		return nil, platform.ErrInvalid
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT revision,kind FROM inbox_events WHERE owner_id=? AND revision>? ORDER BY revision LIMIT 100`, user, after)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var event Event
		if e = rows.Scan(&event.Revision, &event.Kind); e != nil {
			return nil, e
		}
		out = append(out, event)
	}
	return out, rows.Err()
}
func (s Service) Picture(ctx context.Context, user, id string) ([]byte, error) {
	var path string
	var size int64
	e := s.DB.QueryRowContext(ctx, `SELECT picture_key,picture_bytes FROM messages WHERE id=? AND picture_key IS NOT NULL AND NOT recalled AND ((sender=? AND NOT sender_deleted) OR (recipient=? AND NOT recipient_deleted))`, id, user, user).Scan(&path, &size)
	if e != nil {
		return nil, e
	}
	return s.Objects.Read(ctx, path, size)
}
