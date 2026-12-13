// Package operations contains the allowlisted Studio views and audited write commands.
package operations

import (
	"context"
	"database/sql"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/platform"
)

type Service struct{ DB *sql.DB }
type Row struct{ ID, Title, Detail, Status string }

// No account credentials, private conversations, signed URLs or raw error details belong here.
var sections = map[string]string{
	"Videos":           `SELECT id,name,status,IF(video_visible,'Visible','Hidden') FROM songs WHERE video_id IS NOT NULL ORDER BY created_at DESC,id`,
	"Open feedback":    `SELECT id,body,reply,'Open' FROM feedback WHERE reply='' ORDER BY created_at DESC,id`,
	"Replied feedback": `SELECT id,body,reply,'Replied' FROM feedback WHERE reply<>'' ORDER BY created_at DESC,id`,
	"Category mix":     `SELECT t.id,t.name,COUNT(p.id),t.kind FROM taxonomy t LEFT JOIN playlists p ON t.id=p.category AND p.shared GROUP BY t.id ORDER BY COUNT(p.id) DESC,t.id`,
	"Categories":       `SELECT id,name,'',kind FROM taxonomy ORDER BY kind,name,id`,
	"Placements":       `SELECT p.song_id,s.name,CONCAT(p.label,' · #',p.priority,' · ',FROM_UNIXTIME(p.starts_at),' — ',FROM_UNIXTIME(p.ends_at)),CASE WHEN s.status<>'published' THEN 'Hidden' WHEN p.starts_at>UNIX_TIMESTAMP() THEN 'Scheduled' WHEN p.ends_at<=UNIX_TIMESTAMP() THEN 'Expired' ELSE 'Visible' END FROM placements p JOIN songs s ON s.id=p.song_id ORDER BY priority,song_id`,
	"Filters":          `SELECT id,term,'','' FROM blocked_terms ORDER BY term,id`,
	"Artists":          `SELECT a.id,a.name,COUNT(b.id),'' FROM artists a LEFT JOIN albums b ON b.artist_id=a.id GROUP BY a.id ORDER BY a.name,a.id`,
	"Albums":           `SELECT b.id,b.name,a.name,'' FROM albums b JOIN artists a ON a.id=b.artist_id ORDER BY b.name,b.id`,
	"Overview": `SELECT '1','Listeners',COUNT(*),'' FROM accounts WHERE role='listener' AND enabled
 UNION ALL SELECT '2','Published',COUNT(*),'' FROM songs WHERE status='published'
 UNION ALL SELECT '3','Plays',COUNT(*),'' FROM listens WHERE credited
 UNION ALL SELECT '4','Open feedback',COUNT(*),'' FROM feedback WHERE reply=''
 UNION ALL SELECT '5','Failed jobs',COUNT(*),'' FROM assets WHERE status='failed'
 UNION ALL SELECT '6','Playlists',COUNT(*),'' FROM playlists`,
	"Listeners":   `SELECT id,CONCAT(LEFT(name,2),'*** · ',LEFT(id,8)),IF(discoverable,alias,''),IF(enabled,'Enabled','Disabled') FROM accounts WHERE role='listener' ORDER BY id`,
	"Feedback":    `SELECT id,body,reply,IF(reply='','Open','Replied') FROM feedback ORDER BY created_at DESC,id`,
	"Comments":    `SELECT c.id,c.body,s.name,IF(c.hidden,'Hidden','Visible') FROM comments c JOIN songs s ON s.id=c.song_id ORDER BY c.seq DESC`,
	"Jobs":        `SELECT id,kind,CONCAT(LEFT(id,8),' · ',attempt,' × · ',size_bytes,' B'),status FROM assets ORDER BY (status='failed') DESC,available_at DESC,id`,
	"Audit":       `SELECT CAST(id AS CHAR),action,CONCAT(LEFT(actor,8),' → ',LEFT(target,8)),CAST(created_at AS CHAR) FROM audit_log ORDER BY id DESC`,
	"Tracks":      `SELECT s.id,s.name,b.name,s.status FROM songs s JOIN albums b ON b.id=s.album_id ORDER BY s.created_at DESC,s.id`,
	"Daily plays": `SELECT CONCAT(play_day,kind),CONCAT(play_day,' UTC'),SUM(plays),kind FROM daily_plays GROUP BY play_day,kind ORDER BY play_day DESC,kind`,
	"Top tracks":  `SELECT s.id,s.name,SUM(d.plays),'song' FROM daily_plays d JOIN songs s ON s.id=d.target_id WHERE d.kind='song' GROUP BY s.id ORDER BY SUM(d.plays) DESC,s.id`,
}

func (s Service) Page(ctx context.Context, section string, page int) ([]Row, int, error) {
	q, ok := sections[section]
	if !ok || page < 1 || page > 1000000 {
		return nil, 0, platform.ErrInvalid
	}
	// Counts and data use a single snapshot even during concurrent moderation.
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, 0, e
	}
	defer tx.Rollback()
	var total int
	if e = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+q+") AS items(k,t,d,s)").Scan(&total); e != nil {
		return nil, 0, e
	}
	rows, e := tx.QueryContext(ctx, q+" LIMIT 20 OFFSET ?", (page-1)*20)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if e = rows.Scan(&r.ID, &r.Title, &r.Detail, &r.Status); e != nil {
			return nil, 0, e
		}
		out = append(out, r)
	}
	if e = rows.Err(); e != nil {
		return nil, 0, e
	}
	return out, total, tx.Commit()
}

var key = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (s Service) Apply(ctx context.Context, actor, action, text string, ids []string) error {
	text = strings.TrimSpace(text)
	length := utf8.RuneCountInString(text)
	if len(ids) == 0 || len(ids) > 50 || length > 1000 {
		return platform.ErrInvalid
	}
	if (action == "moveTrack" && !key.MatchString(text)) || (action == "renameListener" && length > 60) {
		return platform.ErrInvalid
	}
	if action == "moveTrack" || action == "reply" || action == "blockTerm" || strings.HasPrefix(action, "add") || strings.HasPrefix(action, "rename") {
		if length == 0 || len(ids) != 1 || (action != "reply" && length > 120) {
			return platform.ErrInvalid
		}
	} else if text != "" {
		return platform.ErrInvalid
	}
	sort.Strings(ids)
	for i, id := range ids {
		if !key.MatchString(id) || i > 0 && ids[i-1] == id {
			return platform.ErrInvalid
		}
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	// Check authority again under lock before executing a batch.
	var allowed bool
	e = tx.QueryRowContext(ctx, "SELECT enabled AND NOT read_only AND role='admin' FROM accounts WHERE id=? FOR SHARE", actor).Scan(&allowed)
	if e != nil {
		return e
	}
	if !allowed {
		return platform.ErrForbidden
	}
	for _, id := range ids {
		var r sql.Result
		switch action {
		case "moveTrack":
			r, e = tx.ExecContext(ctx, `UPDATE songs s JOIN albums b ON b.id=? SET s.album_id=b.id WHERE s.id=? AND s.owner_id=? AND s.status='draft'`, text, id, actor)
		case "retire":
			r, e = tx.ExecContext(ctx, `UPDATE songs SET status='retired' WHERE id=? AND owner_id=? AND status='draft'`, id, actor)
		case "recover":
			r, e = tx.ExecContext(ctx, `UPDATE songs SET status='draft' WHERE id=? AND owner_id=? AND status='retired'`, id, actor)
		case "hideVideo", "showVideo":
			r, e = tx.ExecContext(ctx, `UPDATE songs SET video_visible=? WHERE id=? AND owner_id=? AND video_id IS NOT NULL AND video_visible<>?`, action == "showVideo", id, actor, action == "showVideo")
		case "renameListener":
			r, e = tx.ExecContext(ctx, `UPDATE accounts SET alias=? WHERE id=? AND role='listener' AND discoverable`, text, id)
		case "disable", "enable":
			r, e = tx.ExecContext(ctx, "UPDATE accounts SET enabled=?,session_epoch=session_epoch+1 WHERE id=? AND role='listener' AND enabled<>?", action == "enable", id, action == "enable")
		case "revoke":
			r, e = tx.ExecContext(ctx, "UPDATE accounts SET session_epoch=session_epoch+1 WHERE id=? AND role='listener'", id)
		case "reply":
			r, e = tx.ExecContext(ctx, "UPDATE feedback SET reply=? WHERE id=? AND reply=''", text, id)
		case "hide", "restore":
			r, e = tx.ExecContext(ctx, "UPDATE comments SET hidden=? WHERE id=?", action == "hide", id)
		case "retry":
			r, e = tx.ExecContext(ctx, "UPDATE assets SET status='queued',retry_from=attempt,available_at=NOW(6) WHERE id=? AND owner_id=? AND status='failed'", id, actor)
		case "unpublish":
			r, e = tx.ExecContext(ctx, "UPDATE songs SET status='draft' WHERE id=? AND owner_id=? AND status='published'", id, actor)
		case "publish":
			r, e = tx.ExecContext(ctx, "UPDATE songs SET status='published',released_at=COALESCE(released_at,UTC_TIMESTAMP(6)) WHERE id=? AND owner_id=? AND status='draft'", id, actor)
		case "addGenre", "addRegion", "addTag":
			r, e = tx.ExecContext(ctx, "INSERT INTO taxonomy(id,kind,name) VALUES(?,?,?)", id, strings.TrimPrefix(action, "add"), text)
		case "removeCategory":
			r, e = tx.ExecContext(ctx, "DELETE FROM taxonomy WHERE id=? AND NOT EXISTS(SELECT 1 FROM playlists WHERE category=?)", id, id)
		case "blockTerm":
			r, e = tx.ExecContext(ctx, "INSERT INTO blocked_terms(id,term) VALUES(?,?)", id, text)
		case "removeTerm":
			r, e = tx.ExecContext(ctx, "DELETE FROM blocked_terms WHERE id=?", id)
		case "removePlacement":
			r, e = tx.ExecContext(ctx, "DELETE FROM placements WHERE song_id=?", id)
		case "renameArtist":
			r, e = tx.ExecContext(ctx, "UPDATE artists SET name=? WHERE id=?", text, id)
		case "renameAlbum":
			r, e = tx.ExecContext(ctx, "UPDATE albums SET name=? WHERE id=?", text, id)
		case "rename":
			r, e = tx.ExecContext(ctx, "UPDATE songs SET name=? WHERE id=? AND owner_id=?", text, id, actor)
		default:
			return platform.ErrInvalid
		}
		if e != nil {
			return e
		}
		n, e := r.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return platform.ErrConflict
		}
		// A stale projection must not erase songs restored between reading and saving a playlist.
		if action == "publish" || action == "unpublish" {
			if _, e = tx.ExecContext(ctx, `UPDATE playlists p JOIN playlist_items i ON p.id=i.playlist_id SET p.version=p.version+1 WHERE i.song_id=?`, id); e != nil {
				return e
			}
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO audit_log(actor,action,target) VALUES (?,?,?)", actor, action, id); e != nil {
			return e
		}
	}
	return tx.Commit()
}
