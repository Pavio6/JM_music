package transport

import (
	"github.com/Pavio6/JM_music/server/internal/modules/library"
	"github.com/gin-gonic/gin"
)

func playlists(x library.Snapshot, own bool) []Playlist {
	lists := []Playlist{}
	for _, p := range x.Playlists {
		if own && !p.Mine {
			continue
		}
		lists = append(lists, Playlist{Id: p.ID, Ids: p.IDs, Name: p.Name, Version: p.Version, Public: p.Public, Mine: p.Mine, Liked: p.Liked, Category: &p.Category, Label: &p.Label})
	}
	return lists
}
func (h handler) Collections(c *gin.Context) {
	x, e := h.collections.Snapshot(c.Request.Context(), actor(c).ID)
	respond(c, 200, playlists(x, true), e)
}
func (h handler) Curate(c *gin.Context, id string) {
	var p PlaylistInput
	if bind(c, &p) {
		if p.Category == nil || *p.Category == "" {
			c.AbortWithStatus(400)
			return
		}
		respond(c, 204, nil, h.collections.Save(c.Request.Context(), actor(c).ID, library.Playlist{ID: id, Name: p.Name, Category: *p.Category, IDs: p.Ids, Public: p.Public, Version: p.Version}))
	}
}
func (h handler) Library(c *gin.Context) {
	x, e := h.collections.Snapshot(c.Request.Context(), actor(c).ID)
	lists := playlists(x, false)
	artists := make([]Option, len(x.Artists))
	for i, a := range x.Artists {
		artists[i] = Option{Id: a.ID, Name: a.Name}
	}
	top := make([]Option, len(x.TopArtists))
	for i, a := range x.TopArtists {
		top[i] = Option{Id: a.ID, Name: a.Name}
	}
	respond(c, 200, Library{TopArtists: top, Artists: artists, Playlists: lists, Favorites: x.Favorites, Saved: x.Saved, Recent: x.Recent, Top: x.Top, Hot: x.Hot, Rising: x.Rising, Releases: x.Releases, TodayMs: x.TodayMS, AsOf: x.AsOf}, e)
}
func (h handler) SavePlaylist(c *gin.Context, id string) {
	var p PlaylistInput
	if bind(c, &p) {
		respond(c, 204, nil, h.collections.Save(c.Request.Context(), actor(c).ID, library.Playlist{ID: id, Name: p.Name, IDs: p.Ids, Public: p.Public, Version: p.Version}))
	}
}
func (h handler) DeletePlaylist(c *gin.Context, id string, p DeletePlaylistParams) {
	respond(c, 204, nil, h.collections.Delete(c.Request.Context(), actor(c).ID, id, p.Version))
}
func (h handler) Favorite(c *gin.Context, kind, id string) {
	respond(c, 204, nil, h.collections.Favorite(c.Request.Context(), actor(c).ID, kind, id, true))
}
func (h handler) Unfavorite(c *gin.Context, kind, id string) {
	respond(c, 204, nil, h.collections.Favorite(c.Request.Context(), actor(c).ID, kind, id, false))
}
func (h handler) StartMedia(c *gin.Context, id string) {
	var body MediaStart
	if bind(c, &body) {
		respond(c, 204, nil, h.collections.Start(c.Request.Context(), actor(c).ID, id, string(body.Kind), body.Target))
	}
}
func (h handler) RecordListen(c *gin.Context, id string) {
	var p ListenInput
	if bind(c, &p) {
		respond(c, 204, nil, h.collections.Listen(c.Request.Context(), actor(c).ID, id, p.Song, p.ElapsedMs))
	}
}
