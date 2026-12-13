// Package community applies listener visibility and ownership rules at the data boundary.
package community

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/Pavio6/JM_music/server/internal/platform/storage"
	"github.com/go-sql-driver/mysql"
)

type Service struct {
	DB      *sql.DB
	Objects *storage.Bucket
}

var key = regexp.MustCompile(`^[0-9a-f]{32}$`)

func valid(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= 1000
}
func applied(r sql.Result, e error) error {
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e != nil {
		return e
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
func duplicate(e error) bool { var db *mysql.MySQLError; return errors.As(e, &db) && db.Number == 1062 }

type Profile struct {
	ShowFollowers, ShowFollowing, ShowPlaylists bool
	Avatar                                      bool
	ID, Alias, Bio                              string
	Public, Inbox, Following, Follower          bool
	Unread                                      int
}
type Ticket struct{ ID, Text, Reply string }

func (s Service) Directory(ctx context.Context, user string) ([]Profile, []Ticket, error) {
	// A previous conversation must not keep exposing a newly private profile.
	rows, e := s.DB.QueryContext(ctx, `SELECT a.id,IF(a.discoverable OR a.id=?,a.alias,''),IF(a.discoverable OR a.id=?,a.bio,''),a.discoverable,a.inbox,a.avatar_key IS NOT NULL,a.show_followers,a.show_following,a.show_playlists,
 EXISTS(SELECT 1 FROM follows WHERE actor=? AND target=a.id),EXISTS(SELECT 1 FROM follows WHERE actor=a.id AND target=?),
 (SELECT COUNT(*) FROM messages WHERE recipient=? AND sender=a.id AND NOT seen AND NOT recalled AND NOT recipient_deleted) AS unread
 FROM accounts a WHERE a.role='listener' AND a.enabled AND (a.id=? OR a.discoverable OR EXISTS(SELECT 1 FROM messages WHERE (sender=? AND recipient=a.id AND NOT sender_deleted) OR (recipient=? AND sender=a.id AND NOT recipient_deleted)))
 ORDER BY a.id=? DESC,unread DESC,a.id LIMIT 101`, user, user, user, user, user, user, user, user, user)
	if e != nil {
		return nil, nil, e
	}
	defer rows.Close()
	var people []Profile
	for rows.Next() {
		var p Profile
		if e = rows.Scan(&p.ID, &p.Alias, &p.Bio, &p.Public, &p.Inbox, &p.Avatar, &p.ShowFollowers, &p.ShowFollowing, &p.ShowPlaylists, &p.Following, &p.Follower, &p.Unread); e != nil {
			return nil, nil, e
		}
		if !p.Public && p.ID != user {
			p.ShowFollowers, p.ShowFollowing, p.ShowPlaylists = false, false, false
			p.Avatar = false
			p.Inbox = false
			p.Following = false
			p.Follower = false
		}
		people = append(people, p)
	}
	if e = rows.Err(); e != nil {
		return nil, nil, e
	}
	if len(people) == 0 || people[0].ID != user {
		return nil, nil, platform.ErrAuth
	}
	tickets, e := s.DB.QueryContext(ctx, "SELECT id,body,reply FROM feedback WHERE owner_id=? ORDER BY created_at DESC,id LIMIT 100", user)
	if e != nil {
		return nil, nil, e
	}
	defer tickets.Close()
	var items []Ticket
	for tickets.Next() {
		var t Ticket
		if e = tickets.Scan(&t.ID, &t.Text, &t.Reply); e != nil {
			return nil, nil, e
		}
		items = append(items, t)
	}
	return people, items, tickets.Err()
}
func (s Service) Profile(ctx context.Context, user string, p Profile) error {
	alias, bio, public, inbox := p.Alias, p.Bio, p.Public, p.Inbox
	alias = strings.TrimSpace(alias)
	if (public && alias == "") || utf8.RuneCountInString(alias) > 60 || utf8.RuneCountInString(bio) > 240 || (!public && inbox) {
		return platform.ErrInvalid
	}
	_, e := s.DB.ExecContext(ctx, "UPDATE accounts SET alias=?,bio=?,discoverable=?,inbox=?,show_followers=?,show_following=?,show_playlists=? WHERE id=? AND role='listener'", alias, bio, public, inbox, public && p.ShowFollowers, public && p.ShowFollowing, public && p.ShowPlaylists, user)
	return e
}
func (s Service) Follow(ctx context.Context, user, target string, keep bool) error {
	if !key.MatchString(target) || target == user {
		return platform.ErrInvalid
	}
	if !keep {
		_, e := s.DB.ExecContext(ctx, "DELETE FROM follows WHERE actor=? AND target=?", user, target)
		return e
	}
	r, e := s.DB.ExecContext(ctx, `INSERT INTO follows(actor,target) SELECT a.id,b.id FROM accounts a JOIN accounts b ON b.id=? WHERE a.id=? AND a.discoverable AND b.discoverable AND b.enabled AND b.role='listener'`, target, user)
	if duplicate(e) {
		return nil
	}
	return applied(r, e)
}
func (s Service) Feedback(ctx context.Context, user, id, text string, remove bool) error {
	if !key.MatchString(id) {
		return platform.ErrInvalid
	}
	if remove {
		return applied(s.DB.ExecContext(ctx, "DELETE FROM feedback WHERE id=? AND owner_id=? AND reply=''", id, user))
	}
	if !valid(text) {
		return platform.ErrInvalid
	}
	_, e := s.DB.ExecContext(ctx, "INSERT INTO feedback(id,owner_id,body) VALUES(?,?,?)", id, user, text)
	if !duplicate(e) {
		return e
	}
	return applied(s.DB.ExecContext(ctx, "UPDATE feedback SET body=? WHERE id=? AND owner_id=? AND reply=''", text, id, user))
}

type Comment struct {
	Seq                      int64
	ID, Text, Parent, Author string
	Likes                    int
	Liked                    bool
}

func (s Service) Comments(ctx context.Context, user, song string, before int64) ([]Comment, error) {
	rows, e := s.DB.QueryContext(ctx, `SELECT c.seq,c.id,c.body,COALESCE(p.body,''),IF(a.discoverable,a.alias,''),
 (SELECT COUNT(*) FROM comment_likes WHERE comment_id=c.id),EXISTS(SELECT 1 FROM comment_likes WHERE comment_id=c.id AND actor=?)
 FROM comments c JOIN songs s ON s.id=c.song_id JOIN accounts a ON a.id=c.author
 LEFT JOIN comments p ON p.id=c.parent AND NOT p.hidden AND EXISTS(SELECT 1 FROM accounts WHERE id=p.author AND enabled)
 WHERE s.id=? AND s.status='published' AND a.enabled AND NOT c.hidden AND c.seq<? ORDER BY c.seq DESC LIMIT 30`, user, song, before)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var items []Comment
	for rows.Next() {
		var x Comment
		if e = rows.Scan(&x.Seq, &x.ID, &x.Text, &x.Parent, &x.Author, &x.Likes, &x.Liked); e != nil {
			return nil, e
		}
		items = append(items, x)
	}
	return items, rows.Err()
}
func (s Service) Comment(ctx context.Context, user, song, parent, text string) error {
	if !valid(text) || !key.MatchString(song) || (parent != "" && !key.MatchString(parent)) {
		return platform.ErrInvalid
	}
	return applied(s.DB.ExecContext(ctx, `INSERT INTO comments(id,author,song_id,parent,body) SELECT ?,?,s.id,p.id,? FROM songs s LEFT JOIN comments p ON p.id=? AND p.song_id=s.id AND NOT p.hidden WHERE s.id=? AND s.status='published' AND (?='' OR p.id IS NOT NULL) AND NOT EXISTS(SELECT 1 FROM blocked_terms WHERE LOCATE(term,?)>0)`, platform.ID(), user, text, parent, song, parent, text))
}
func (s Service) Like(ctx context.Context, user, id string, keep bool) error {
	if !keep {
		_, e := s.DB.ExecContext(ctx, "DELETE FROM comment_likes WHERE actor=? AND comment_id=?", user, id)
		return e
	}
	r, e := s.DB.ExecContext(ctx, `INSERT INTO comment_likes(actor,comment_id) SELECT ?,c.id FROM comments c JOIN songs s ON s.id=c.song_id WHERE c.id=? AND NOT c.hidden AND s.status='published'`, user, id)
	if duplicate(e) {
		return nil
	}
	return applied(r, e)
}
