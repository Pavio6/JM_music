// Package library owns listener collections and play accounting.
package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/go-sql-driver/mysql"
)

type Service struct{ DB *sql.DB }
type Playlist struct {
	Liked                     bool
	ID, Name, Category, Label string
	IDs                       []string
	Version                   int
	Public, Mine              bool
}
type Artist struct{ ID, Name string }
type Snapshot struct {
	Artists, TopArtists                                  []Artist
	Playlists                                            []Playlist
	Favorites, Saved, Recent, Top, Hot, Rising, Releases []string
	TodayMS                                              int64
	AsOf                                                 string
}

var validID = regexp.MustCompile(`^[a-f0-9]{32}$`)

func changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return platform.ErrConflict
	}
	return nil
}
func (s Service) Save(ctx context.Context, user string, p Playlist) error {
	p.Name = strings.TrimSpace(p.Name)
	if !validID.MatchString(p.ID) || p.Name == "" || utf8.RuneCountInString(p.Name) > 120 || p.Version < 0 || p.Version >= 1<<31-1 || p.IDs == nil || len(p.IDs) > 100 {
		return platform.ErrInvalid
	}
	for _, id := range p.IDs {
		if !validID.MatchString(id) {
			return platform.ErrInvalid
		}
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if p.Category != "" {
		if !validID.MatchString(p.Category) || (len(p.IDs) == 0 && p.Version == 0) {
			return platform.ErrInvalid
		}
		var category string
		if e = tx.QueryRowContext(ctx, `SELECT t.id FROM taxonomy t JOIN accounts a ON a.id=? WHERE t.id=? AND a.role='admin' AND a.enabled AND NOT a.read_only FOR SHARE`, user, p.Category).Scan(&category); e != nil {
			return e
		}
	}
	if p.Version == 0 {
		_, e = tx.ExecContext(ctx, "INSERT INTO playlists(id,owner_id,name,shared,version) VALUES(?,?,?,?,1)", p.ID, user, p.Name, p.Public)
	} else {
		// Acquire the owner/version lock before replacing the ordered entries.
		e = changed(tx.ExecContext(ctx, "UPDATE playlists SET name=?,shared=?,version=version+1 WHERE id=? AND owner_id=? AND version=?", p.Name, p.Public, p.ID, user, p.Version))
	}
	if e != nil {
		return e
	}
	if p.Category != "" {
		if _, e = tx.ExecContext(ctx, "UPDATE playlists SET category=? WHERE id=?", p.Category, p.ID); e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO audit_log(actor,action,target) VALUES(?,'curate',?)`, user, p.ID); e != nil {
			return e
		}
	}
	// Metadata edits round-trip only visible IDs. Never rewrite the hidden positions from that projection.
	if p.Version > 0 {
		rows, err := tx.QueryContext(ctx, `SELECT i.song_id,s.status='published' FROM playlist_items i JOIN songs s ON i.song_id=s.id WHERE i.playlist_id=? ORDER BY i.position FOR SHARE`, p.ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var visible []string
		hidden := false
		for rows.Next() {
			var id string
			var available bool
			if err = rows.Scan(&id, &available); err != nil {
				return err
			}
			if available {
				visible = append(visible, id)
			} else {
				hidden = true
			}
		}
		if err = rows.Err(); err != nil {
			return err
		}
		if slices.Equal(visible, p.IDs) {
			return tx.Commit()
		}
		if hidden {
			return platform.ErrConflict
		}
	}
	if p.Category != "" && len(p.IDs) == 0 {
		return platform.ErrInvalid
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM playlist_items WHERE playlist_id=?", p.ID); e != nil {
		return e
	}
	if len(p.IDs) > 0 {
		data, e := json.Marshal(p.IDs)
		if e != nil {
			return e
		}
		res, e := tx.ExecContext(ctx, `INSERT INTO playlist_items(playlist_id,position,song_id)
 SELECT ?,j.pos,s.id FROM JSON_TABLE(CAST(? AS JSON),'$[*]' COLUMNS(pos FOR ORDINALITY, song CHAR(32) PATH '$')) j JOIN songs s ON s.id=CAST(j.song AS BINARY) WHERE s.status='published'`, p.ID, string(data))
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if int(n) != len(p.IDs) {
			return platform.ErrInvalid
		}
	}
	return tx.Commit()
}
func (s Service) Delete(ctx context.Context, user, id string, version int) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = changed(tx.ExecContext(ctx, "DELETE FROM playlists WHERE id=? AND owner_id=? AND version=?", id, user, version)); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM favorites WHERE kind='playlist' AND target_id=?", id); e != nil {
		return e
	}
	return tx.Commit()
}
func (s Service) Favorite(ctx context.Context, user, kind, id string, keep bool) error {
	if !validID.MatchString(id) || (kind != "song" && kind != "playlist" && kind != "artist") {
		return platform.ErrInvalid
	}
	if !keep {
		_, e := s.DB.ExecContext(ctx, "DELETE FROM favorites WHERE user_id=? AND kind=? AND target_id=?", user, kind, id)
		return e
	}
	visibility := "SELECT ?,?,id FROM songs WHERE id=? AND status='published'"
	args := []any{user, kind, id}
	if kind == "artist" {
		visibility = "SELECT ?,?,a.id FROM artists a WHERE a.id=? AND EXISTS(SELECT 1 FROM albums b JOIN songs s ON s.album_id=b.id WHERE b.artist_id=a.id AND s.status='published')"
	}
	if kind == "playlist" {
		visibility = "SELECT ?,?,id FROM playlists WHERE id=? AND (shared OR owner_id=?)"
		args = append(args, user)
	}
	r, e := s.DB.ExecContext(ctx, "INSERT INTO favorites(user_id,kind,target_id) "+visibility, args...)
	var duplicate *mysql.MySQLError
	if errors.As(e, &duplicate) && duplicate.Number == 1062 {
		return nil
	}
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return e
}

// Listen accepts cumulative audible time. Retries and reordered heartbeats never add extra plays.
func (s Service) Listen(ctx context.Context, user, event, song string, elapsed int) error {
	if !validID.MatchString(event) || !validID.MatchString(song) || elapsed < 1 {
		return platform.ErrInvalid
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var duration int
	var received time.Time
	if e = tx.QueryRowContext(ctx, `SELECT a.duration_ms,UTC_TIMESTAMP(3) FROM songs s JOIN assets a ON a.id=s.audio_id WHERE s.id=? AND s.status='published' FOR SHARE`, song).Scan(&duration, &received); e != nil {
		return e
	}
	if elapsed > duration {
		return platform.ErrInvalid
	}
	if e = recordListen(ctx, tx, user, event, song, elapsed, elapsed >= min(30000, (duration+1)/2), received); e != nil {
		return e
	}
	return tx.Commit()
}

func recordListen(ctx context.Context, tx *sql.Tx, user, event, song string, elapsed int, credited bool, received time.Time) error {
	// Lock the event before computing the delta, including concurrent first reports.
	start := received.Add(-time.Duration(elapsed) * time.Millisecond)
	_, e := tx.ExecContext(ctx, `INSERT INTO listens(user_id,event_id,song_id,elapsed_ms,credited,started_at) VALUES(?,?,?,0,FALSE,?) ON DUPLICATE KEY UPDATE event_id=event_id`, user, event, song, start)
	if e != nil {
		return e
	}
	var stored string
	var previous int
	var wasCredited bool
	if e = tx.QueryRowContext(ctx, "SELECT song_id,elapsed_ms,credited FROM listens WHERE user_id=? AND event_id=? FOR UPDATE", user, event).Scan(&stored, &previous, &wasCredited); e != nil {
		return e
	}
	if stored != song {
		return platform.ErrConflict
	}
	if elapsed <= previous {
		return nil
	}
	if _, e = tx.ExecContext(ctx, `UPDATE listens SET elapsed_ms=?,credited=credited OR ? WHERE user_id=? AND event_id=?`, elapsed, credited, user, event); e != nil {
		return e
	}
	// Anchor only the new audible interval at server receipt. Gaps between reports may be pauses.
	for cursor := received.Add(-time.Duration(elapsed-previous) * time.Millisecond); cursor.Before(received); {
		day := cursor.UTC().Truncate(24 * time.Hour)
		end := day.Add(24 * time.Hour)
		if end.After(received) {
			end = received
		}
		ms := end.Sub(cursor).Milliseconds()
		if _, e = tx.ExecContext(ctx, `INSERT INTO listen_days(user_id,play_day,event_id,elapsed_ms) VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE elapsed_ms=elapsed_ms+?`, user, day, event, ms, ms); e != nil {
			return e
		}
		cursor = end
	}
	// The archive counts starts, not duration buckets. A crossing must not create a second play.
	if credited && !wasCredited {
		_, e = tx.ExecContext(ctx, `INSERT INTO pending_days SELECT DATE(started_at) FROM listens WHERE user_id=? AND event_id=? ON DUPLICATE KEY UPDATE play_day=play_day`, user, event)
	}
	return e
}

func (s Service) Snapshot(ctx context.Context, user string) (Snapshot, error) {
	out := Snapshot{Playlists: []Playlist{}, AsOf: time.Now().UTC().Format(time.RFC3339)}
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT p.id,p.name,p.version,p.shared,p.owner_id=?,s.id,COALESCE(t.id,''),COALESCE(t.name,''),f.target_id IS NOT NULL FROM
 (SELECT * FROM playlists WHERE owner_id=? OR shared ORDER BY owner_id=? DESC,category IS NOT NULL DESC,updated_at DESC,id LIMIT 100) p
 LEFT JOIN taxonomy t ON p.category=t.id
 LEFT JOIN favorites f ON f.user_id=? AND f.kind='playlist' AND f.target_id=p.id
 LEFT JOIN playlist_items i ON i.playlist_id=p.id LEFT JOIN songs s ON s.id=i.song_id AND s.status='published'
 ORDER BY p.owner_id=? DESC,p.updated_at DESC,p.id,i.position`, user, user, user, user, user)
	if e != nil {
		return out, e
	}
	defer rows.Close()
	for rows.Next() {
		var p Playlist
		var song sql.NullString
		if e = rows.Scan(&p.ID, &p.Name, &p.Version, &p.Public, &p.Mine, &song, &p.Category, &p.Label, &p.Liked); e != nil {
			return out, e
		}
		n := len(out.Playlists)
		if n == 0 || out.Playlists[n-1].ID != p.ID {
			p.IDs = []string{}
			out.Playlists = append(out.Playlists, p)
		}
		if song.Valid {
			last := &out.Playlists[len(out.Playlists)-1]
			last.IDs = append(last.IDs, song.String)
		}
	}
	if e = rows.Err(); e != nil {
		return out, e
	}
	if e = tx.QueryRowContext(ctx, "SELECT COALESCE(SUM(elapsed_ms),0) FROM listen_days WHERE user_id=? AND play_day=UTC_DATE()", user).Scan(&out.TodayMS); e != nil {
		return out, e
	}
	// Use one read snapshot so the charts and library agree on publication status.
	for _, q := range []struct {
		dest *[]string
		sql  string
		args []any
	}{
		{&out.Favorites, `SELECT s.id FROM favorites f JOIN songs s ON s.id=f.target_id WHERE f.user_id=? AND f.kind='song' AND s.status='published' ORDER BY f.created_at DESC,s.id LIMIT 100`, []any{user}},
		{&out.Saved, `SELECT p.id FROM favorites f JOIN playlists p ON p.id=f.target_id WHERE f.user_id=? AND f.kind='playlist' AND (p.shared OR p.owner_id=?) ORDER BY f.created_at DESC,p.id LIMIT 100`, []any{user, user}},
		{&out.Recent, `SELECT s.id FROM listens l JOIN songs s ON l.song_id=s.id WHERE l.user_id=? AND s.status='published' GROUP BY s.id ORDER BY MAX(l.started_at) DESC,s.id LIMIT 100`, []any{user}},
		{&out.Top, `SELECT s.id FROM listens l JOIN songs s ON l.song_id=s.id WHERE l.user_id=? AND s.status='published' AND l.credited GROUP BY s.id ORDER BY COUNT(*) DESC,s.id LIMIT 50`, []any{user}},
		{&out.Hot, `SELECT s.id FROM songs s LEFT JOIN listens l ON l.song_id=s.id AND l.credited WHERE s.status='published' GROUP BY s.id ORDER BY COUNT(l.event_id) DESC,s.id LIMIT 50`, nil},
		{&out.Rising, `SELECT s.id FROM listens l JOIN songs s ON s.id=l.song_id WHERE s.status='published' AND l.credited AND l.started_at>=UTC_DATE()-INTERVAL 2 DAY AND l.started_at<UTC_DATE() GROUP BY s.id ORDER BY SUM(IF(l.started_at>=UTC_DATE()-INTERVAL 1 DAY,1,-1)) DESC,s.id LIMIT 50`, nil},
		{&out.Releases, `SELECT s.id FROM songs s LEFT JOIN listens l ON l.song_id=s.id AND l.credited WHERE s.status='published' AND s.released_at>=UTC_DATE()-INTERVAL 30 DAY AND s.released_at<UTC_DATE() GROUP BY s.id ORDER BY COUNT(l.event_id) DESC,s.id LIMIT 50`, nil},
	} {
		*q.dest = []string{}
		r, e := tx.QueryContext(ctx, q.sql, q.args...)
		if e != nil {
			return out, e
		}
		for r.Next() {
			var id string
			if e = r.Scan(&id); e != nil {
				r.Close()
				return out, e
			}
			*q.dest = append(*q.dest, id)
		}
		if e = r.Err(); e != nil {
			return out, e
		}
	}
	artists, e := tx.QueryContext(ctx, `SELECT a.id,a.name FROM favorites f JOIN artists a ON a.id=f.target_id WHERE f.user_id=? AND f.kind='artist' AND EXISTS(SELECT 1 FROM albums b JOIN songs s ON s.album_id=b.id WHERE b.artist_id=a.id AND s.status='published') ORDER BY f.created_at DESC,a.id LIMIT 100`, user)
	if e != nil {
		return out, e
	}
	defer artists.Close()
	for artists.Next() {
		var a Artist
		if e = artists.Scan(&a.ID, &a.Name); e != nil {
			return out, e
		}
		out.Artists = append(out.Artists, a)
	}
	if e = artists.Err(); e != nil {
		return out, e
	}
	leaders, e := tx.QueryContext(ctx, `SELECT a.id,a.name FROM listens l JOIN songs s ON l.song_id=s.id JOIN albums b ON s.album_id=b.id JOIN artists a ON b.artist_id=a.id WHERE l.user_id=? AND l.credited AND s.status='published' GROUP BY a.id ORDER BY COUNT(*) DESC,a.id LIMIT 10`, user)
	if e != nil {
		return out, e
	}
	defer leaders.Close()
	for leaders.Next() {
		var a Artist
		if e = leaders.Scan(&a.ID, &a.Name); e != nil {
			return out, e
		}
		out.TopArtists = append(out.TopArtists, a)
	}
	if e = leaders.Err(); e != nil {
		return out, e
	}
	return out, tx.Commit()
}
