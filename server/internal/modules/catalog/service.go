// Package catalog manages credits, drafts and publication.
package catalog

import (
	"context"
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/modules/catalog/store"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/Pavio6/JM_music/server/internal/platform/storage"
)

// Service publishes only immutable, verified assets.
type Service struct {
	DB      *sql.DB
	Queries *store.Queries
	Objects *storage.Bucket
}

func valid(name string) bool {
	return strings.TrimSpace(name) != "" && utf8.RuneCountInString(name) <= 120
}

// AddArtist creates a unique credit.
func (s Service) AddArtist(ctx context.Context, name string) (string, error) {
	if !valid(name) {
		return "", platform.ErrInvalid
	}
	id := platform.ID()
	return id, s.Queries.AddArtist(ctx, store.AddArtistParams{ID: id, Name: name})
}

// AddAlbum attaches the album to an existing artist.
func (s Service) AddAlbum(ctx context.Context, name, artist string) (string, error) {
	if !valid(name) || artist == "" {
		return "", platform.ErrInvalid
	}
	id := platform.ID()
	return id, s.Queries.AddAlbum(ctx, store.AddAlbumParams{ID: id, Name: name, ArtistID: artist})
}

// Draft checks ownership, purpose and readiness in the same statement as creation.
func (s Service) Draft(ctx context.Context, owner, name, album, audio, cover, lyrics string) (string, error) {
	if !valid(name) {
		return "", platform.ErrInvalid
	}
	id := platform.ID()
	res, e := s.DB.ExecContext(ctx, `INSERT INTO songs(id,name,album_id,owner_id,audio_id,cover_id,lyrics_id)
 SELECT ?,?,?,?,a.id,c.id,l.id FROM assets a
 JOIN assets c ON c.id=? AND c.kind='cover' AND c.owner_id=a.owner_id AND c.status='ready'
 LEFT JOIN assets l ON l.id=? AND l.kind='lyrics' AND l.owner_id=a.owner_id AND l.status='ready'
 WHERE a.id=? AND a.owner_id=? AND a.kind='audio' AND a.status='ready' AND (?='' OR l.id IS NOT NULL)`, id, name, album, owner, cover, lyrics, audio, owner, lyrics)
	if e != nil {
		return "", e
	}
	n, e := res.RowsAffected()
	if n != 1 {
		return "", platform.ErrInvalid
	}
	return id, e
}

// Publish commits the state change and the audit entry together.
func (s Service) Publish(ctx context.Context, owner, id string) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	res, e := tx.ExecContext(ctx, "UPDATE songs SET status='published' WHERE id=? AND owner_id=? AND status='draft'", id, owner)
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return platform.ErrConflict
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO audit_log(actor,action,target) VALUES (?,'publish',?)", owner, id)
	if e != nil {
		return e
	}
	return tx.Commit()
}

// Songs includes private drafts only for their owner in the studio.
func (s Service) Songs(ctx context.Context, studioOwner, q string, ids []string) ([]store.SongsRow, error) {
	if utf8.RuneCountInString(q) > 120 || len(ids) > 100 {
		return nil, platform.ErrInvalid
	}
	rows, e := s.Queries.Songs(ctx, store.SongsParams{StudioOwner: studioOwner, Term: q, EmptySearch: q == "", FullCatalog: len(ids) == 0, SongIds: ids})
	if e != nil {
		return nil, e
	}
	for i := range rows {
		rows[i].Cover, e = s.Objects.URL(ctx, rows[i].Cover)
		if e != nil {
			return nil, e
		}
	}
	return rows, nil
}

// Grant signs only published sources or the caller's own draft.
func (s Service) Grant(ctx context.Context, owner, id string) (string, string, error) {
	row, e := s.Queries.Source(ctx, store.SourceParams{ID: id, OwnerID: owner})
	if e != nil {
		return "", "", e
	}
	url, e := s.Objects.URL(ctx, row.ObjectKey)
	if e != nil || row.Lyrics == "" {
		return url, "", e
	}
	lyrics, e := s.Objects.URL(ctx, row.Lyrics)
	return url, lyrics, e
}
