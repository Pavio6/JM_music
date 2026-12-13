package community

import (
	"context"
	"github.com/Pavio6/JM_music/server/internal/platform"
)

type Message struct {
	Seq                  int64
	ID, Text             string
	Mine, Recalled, Read bool
}

func (s Service) Messages(ctx context.Context, user, peer string, before int64) ([]Message, error) {
	rows, e := s.DB.QueryContext(ctx, `SELECT seq,id,IF(recalled,'',body),sender=?,recalled,seen FROM messages WHERE seq<? AND ((sender=? AND recipient=? AND NOT sender_deleted) OR (sender=? AND recipient=? AND NOT recipient_deleted)) ORDER BY seq DESC LIMIT 30`, user, before, user, peer, peer, user)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var items []Message
	for rows.Next() {
		var m Message
		if e = rows.Scan(&m.Seq, &m.ID, &m.Text, &m.Mine, &m.Recalled, &m.Read); e != nil {
			return nil, e
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
func (s Service) Send(ctx context.Context, user, peer, id, text string) error {
	if !valid(text) || !key.MatchString(peer) || !key.MatchString(id) || peer == user {
		return platform.ErrInvalid
	}
	// Permission is checked in the insert, never inferred from the contact list.
	r, e := s.DB.ExecContext(ctx, `INSERT INTO messages(id,sender,recipient,body) SELECT ?,a.id,b.id,? FROM accounts a JOIN accounts b ON b.id=? WHERE a.id=? AND a.discoverable AND a.enabled AND b.role='listener' AND b.enabled AND b.discoverable AND b.inbox`, id, text, peer, user)
	if duplicate(e) {
		var same bool
		e = s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM messages WHERE id=? AND sender=? AND recipient=? AND BINARY body=BINARY ? AND NOT recalled)`, id, user, peer, text).Scan(&same)
		if e != nil {
			return e
		}
		if !same {
			return platform.ErrConflict
		}
		return nil
	}
	if e != nil {
		return e
	}
	if n, e := r.RowsAffected(); e != nil {
		return e
	} else if n == 0 {
		return platform.ErrForbidden
	}
	return nil
}
func (s Service) Mark(ctx context.Context, user, id string, recall bool) (string, error) {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return "", e
	}
	defer tx.Rollback()
	var peer string
	if recall {
		e = tx.QueryRowContext(ctx, "SELECT recipient FROM messages WHERE id=? AND sender=? AND NOT sender_deleted AND sent_at>=UTC_TIMESTAMP(6)-INTERVAL 2 MINUTE FOR UPDATE", id, user).Scan(&peer)
		if e == nil {
			_, e = tx.ExecContext(ctx, "UPDATE messages SET body='',recalled=TRUE WHERE id=? AND sender=?", id, user)
		}
	} else {
		var seq int64
		e = tx.QueryRowContext(ctx, "SELECT sender,seq FROM messages WHERE id=? AND recipient=? AND NOT recipient_deleted FOR UPDATE", id, user).Scan(&peer, &seq)
		if e == nil {
			_, e = tx.ExecContext(ctx, "UPDATE messages SET seen=TRUE WHERE sender=? AND recipient=? AND seq<=? AND NOT recipient_deleted", peer, user, seq)
		}
	}
	if e != nil {
		return "", e
	}
	return peer, tx.Commit()
}
func (s Service) Clear(ctx context.Context, user, peer string) error {
	_, e := s.DB.ExecContext(ctx, `UPDATE messages SET sender_deleted=sender_deleted OR sender=?,recipient_deleted=recipient_deleted OR recipient=? WHERE (sender=? AND recipient=?) OR (sender=? AND recipient=?)`, user, user, user, peer, peer, user)
	return e
}
