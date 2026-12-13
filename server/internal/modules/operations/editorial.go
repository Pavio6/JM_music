package operations

import (
	"context"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"strings"
	"unicode/utf8"
)

type Placement struct {
	Song, Label string
	Start, End  int64
	Priority    int
}

func (s Service) Schedule(ctx context.Context, actor string, p Placement) error {
	p.Label = strings.TrimSpace(p.Label)
	if !key.MatchString(p.Song) || p.Label == "" || utf8.RuneCountInString(p.Label) > 60 || p.Priority < 1 || p.Priority > 999 || p.Start <= 0 || p.End <= p.Start || p.End > 4102444800 {
		return platform.ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var id string
	if e = tx.QueryRowContext(ctx, `SELECT s.id FROM songs s JOIN accounts a ON a.id=s.owner_id WHERE s.id=? AND a.id=? AND a.enabled AND a.role='admin' AND NOT a.read_only AND s.status='published' FOR UPDATE`, p.Song, actor).Scan(&id); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO placements(song_id,label,starts_at,ends_at,priority) VALUES(?,?,?,?,?) AS slot ON DUPLICATE KEY UPDATE label=slot.label,starts_at=slot.starts_at,ends_at=slot.ends_at,priority=slot.priority`, id, p.Label, p.Start, p.End, p.Priority); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "INSERT INTO audit_log(actor,action,target) VALUES(?,'schedule',?)", actor, id); e != nil {
		return e
	}
	return tx.Commit()
}
func (s Service) Placements(ctx context.Context) ([]Placement, error) {
	rows, e := s.DB.QueryContext(ctx, `SELECT song_id,label FROM placements p JOIN songs s ON s.id=p.song_id WHERE s.status='published' AND p.starts_at<=UNIX_TIMESTAMP() AND p.ends_at>UNIX_TIMESTAMP() ORDER BY p.priority,p.song_id LIMIT 10`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Placement
	for rows.Next() {
		var p Placement
		if e = rows.Scan(&p.Song, &p.Label); e != nil {
			return nil, e
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
