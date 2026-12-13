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

type Draft struct {
	Name, Album, Audio, Cover, Lyrics, Video string
	Downloadable                             bool
}

// Draft checks ownership, purpose and readiness in the same statement as creation.
func (s Service) Draft(ctx context.Context, owner string, d Draft) (string, error) {
	if !valid(d.Name) {
		return "", platform.ErrInvalid
	}
	id := platform.ID()
	res, e := s.DB.ExecContext(ctx, `INSERT INTO songs(id,name,album_id,owner_id,audio_id,cover_id,lyrics_id,video_id,downloadable)
 SELECT ?,?,?,?,a.id,c.id,l.id,v.id,? FROM assets a
 JOIN assets c ON c.id=? AND c.kind='cover' AND c.owner_id=a.owner_id AND c.status='ready'
 LEFT JOIN assets l ON l.id=? AND l.kind='lyrics' AND l.owner_id=a.owner_id AND l.status='ready'
 LEFT JOIN assets v ON v.id=? AND v.kind='video' AND v.owner_id=a.owner_id AND v.status='ready'
 WHERE a.id=? AND a.owner_id=? AND a.kind='audio' AND a.status='ready' AND (?='' OR l.id IS NOT NULL) AND (?='' OR v.id IS NOT NULL)`, id, d.Name, d.Album, owner, d.Downloadable, d.Cover, d.Lyrics, d.Video, d.Audio, owner, d.Lyrics, d.Video)
	if e != nil {
		return "", e
	}
	n, e := res.RowsAffected()
	if n != 1 {
		return "", platform.ErrInvalid
	}
	return id, e
}

// Songs includes private drafts only for their owner in the studio.
type Search struct{ Viewer, Field, Artist, Album string }

func (s Service) Songs(ctx context.Context, studioOwner, q string, ids []string, f Search) ([]store.SongsRow, error) {
	switch f.Field {
	case "", "all", "artist", "album", "track", "video":
	default:
		return nil, platform.ErrInvalid
	}
	if (f.Artist != "" && len(f.Artist) != 32) || (f.Album != "" && len(f.Album) != 32) {
		return nil, platform.ErrInvalid
	}
	if utf8.RuneCountInString(q) > 120 || len(ids) > 100 {
		return nil, platform.ErrInvalid
	}
	rows, e := s.Queries.Songs(ctx, store.SongsParams{Viewer: f.Viewer, StudioOwner: studioOwner, Category: f.Field, ArtistID: f.Artist, AnyArtist: f.Artist == "", AlbumID: f.Album, AnyAlbum: f.Album == "", AnyMedia: f.Field != "video", Term: q, EmptySearch: q == "", FullCatalog: len(ids) == 0, SongIds: ids})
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

func (s Service) Video(ctx context.Context, owner, id string) (string, error) {
	var key string
	e := s.DB.QueryRowContext(ctx, `SELECT a.object_key FROM songs s JOIN assets a ON s.video_id=a.id WHERE s.id=? AND ((s.status='published' AND s.video_visible) OR s.owner_id=?) AND a.status='ready'`, id, owner).Scan(&key)
	if e != nil {
		return "", e
	}
	return s.Objects.URL(ctx, key)
}

// Download never inherits draft preview or general playback privileges.
func (s Service) Download(ctx context.Context, id string) (string, error) {
	var key, mime string
	e := s.DB.QueryRowContext(ctx, `SELECT a.object_key,a.mime FROM songs s JOIN assets a ON s.audio_id=a.id WHERE s.id=? AND s.status='published' AND s.downloadable AND a.status='ready'`, id).Scan(&key, &mime)
	if e != nil {
		return "", e
	}
	return s.Objects.Download(ctx, key, mime)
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
