// Package transport adapts the OpenAPI contract to Gin.
package transport

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/modules/catalog"
	"github.com/Pavio6/JM_music/server/internal/modules/catalog/store"
	"github.com/Pavio6/JM_music/server/internal/modules/community"
	"github.com/Pavio6/JM_music/server/internal/modules/identity"
	"github.com/Pavio6/JM_music/server/internal/modules/library"
	"github.com/Pavio6/JM_music/server/internal/modules/media"
	"github.com/Pavio6/JM_music/server/internal/modules/operations"
	"github.com/Pavio6/JM_music/server/internal/modules/playback"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

type handler struct {
	ops          operations.Service
	auth         identity.Service
	library      catalog.Service
	media        media.Service
	queues       playback.Service
	collections  library.Service
	social       community.Service
	role, origin string
}

// Router binds the site role to a dedicated listener, never to a client-supplied header.
func Router(r app.Resources, admin bool) http.Handler {
	h := handler{ops: operations.Service{DB: r.DB}, social: community.Service{DB: r.DB, Objects: r.Objects}, collections: library.Service{DB: r.DB}, auth: identity.Service{DB: r.DB, Cache: r.Cache}, library: catalog.Service{DB: r.DB, Objects: r.Objects, Queries: store.New(r.DB)}, media: media.Service{DB: r.DB, Objects: r.Objects}, queues: playback.Service{DB: r.DB}, role: "listener", origin: "http://127.0.0.1:5173"}
	if admin {
		h.role = "admin"
		h.origin = "http://localhost:5174"
	}
	g := gin.New()
	_ = g.SetTrustedProxies(nil)
	g.Use(gin.Recovery())
	g.GET("/health", func(c *gin.Context) { c.Status(204) })
	group := g.Group("/api/v1", h.guard)
	RegisterHandlersWithOptions(group, h, GinServerOptions{ErrorHandler: func(c *gin.Context, _ error, _ int) { fail(c, platform.ErrInvalid) }})
	return g
}
func databaseCode(err error) uint16 {
	var dbErr *mysql.MySQLError
	if errors.As(err, &dbErr) {
		return dbErr.Number
	}
	return 0
}

func fail(c *gin.Context, e error) {
	status, code := 500, "internal"
	var dbErr *mysql.MySQLError
	switch {
	case errors.Is(e, platform.ErrInvalid), errors.As(e, &dbErr) && dbErr.Number == 1452:
		status, code = 400, "invalid_input"
	case errors.Is(e, platform.ErrAuth):
		status, code = 401, "unauthorized"
	case errors.Is(e, platform.ErrForbidden):
		status, code = 403, "forbidden"
	case errors.Is(e, sql.ErrNoRows):
		status, code = 404, "not_found"
	case errors.Is(e, platform.ErrConflict), errors.As(e, &dbErr) && dbErr.Number == 1062:
		status, code = 409, "conflict"
	case errors.Is(e, platform.ErrLimited):
		status, code = 429, "rate_limited"
	default:
		slog.Error("request failed", "route", c.FullPath(), "request_id", c.GetString("requestID"), "mysql_code", databaseCode(e))
	}
	c.AbortWithStatusJSON(status, Error{Code: code, Message: http.StatusText(status), RequestId: c.GetString("requestID")})
}
func (h handler) guard(c *gin.Context) {
	c.Set("requestID", platform.ID())
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	timeout := 10 * time.Second
	if c.FullPath() == "/api/v1/me/events" {
		timeout = 30 * time.Minute
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	path := strings.TrimPrefix(c.FullPath(), "/api/v1")
	limit := int64(32768)
	if path == "/me/avatar" || path == "/me/conversations/:peer/pictures/:id" {
		limit = 2 << 20
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	registration := path == "/registrations" || path == "/registration-challenges"
	admin := h.role == "admin"
	if !admin && (strings.HasPrefix(path, "/admin/") || strings.HasPrefix(path, "/uploads")) || admin && (registration || path == "/sessions" || strings.HasPrefix(path, "/me/")) {
		fail(c, platform.ErrForbidden)
		return
	}
	write := c.Request.Method != "GET"
	if (write || path == "/me/events") && c.GetHeader("Origin") != h.origin {
		fail(c, platform.ErrForbidden)
		return
	}
	if registration || path == "/sessions" || path == "/admin/sessions" {
		c.Next()
		return
	}
	token, _ := c.Cookie("jm_" + h.role)
	user, e := h.auth.Resolve(ctx, h.role, token)
	if e != nil {
		fail(c, e)
		return
	}
	if write && subtle.ConstantTimeCompare([]byte(user.CSRF), []byte(c.GetHeader("X-CSRF-Token"))) != 1 {
		fail(c, platform.ErrForbidden)
		return
	}
	if write && user.ReadOnly && !(path == "/me" && c.Request.Method == "DELETE") {
		fail(c, platform.ErrForbidden)
		return
	}
	c.Set("user", user)
	c.Next()
}
func actor(c *gin.Context) identity.Session { return c.MustGet("user").(identity.Session) }
func bind(c *gin.Context, v any) bool {
	if c.ContentType() != "application/json" || c.ShouldBindJSON(v) != nil {
		fail(c, platform.ErrInvalid)
		return false
	}
	return true
}
func respond(c *gin.Context, status int, v any, e error) {
	if e != nil {
		fail(c, e)
		return
	}
	if status == 204 {
		c.Status(204)
		return
	}
	c.JSON(status, v)
}
func (h handler) cookie(c *gin.Context, value string, age int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("jm_"+h.role, value, age, "/api/v1", "", c.Request.TLS != nil, true)
}
func (h handler) Login(c *gin.Context) {
	var req Credentials
	if !bind(c, &req) {
		return
	}
	token, u, e := h.auth.Login(c.Request.Context(), h.role, req.Name, req.Password, c.ClientIP())
	if e != nil {
		fail(c, e)
		return
	}
	h.cookie(c, token, 28800)
	c.Set("user", u)
	h.Me(c)
}
func (h handler) AdminLogin(c *gin.Context) { h.Login(c) }
func (h handler) Me(c *gin.Context) {
	u := actor(c)
	c.JSON(200, Session{Role: u.Role, Name: u.Name, Csrf: u.CSRF, ReadOnly: u.ReadOnly})
}
func (h handler) Logout(c *gin.Context) {
	token, _ := c.Cookie("jm_" + h.role)
	e := h.auth.Logout(c.Request.Context(), h.role, token)
	// Keep the cookie on storage failure so the caller can retry revocation.
	if e == nil {
		h.cookie(c, "", -1)
	}
	respond(c, 204, nil, e)
}

func (h handler) Artists(c *gin.Context) {
	rows, e := h.library.Queries.Artists(c.Request.Context())
	opts := make([]Option, len(rows))
	for i, v := range rows {
		opts[i] = Option{Id: v.ID, Name: v.Name}
	}
	respond(c, 200, opts, e)
}
func (h handler) Albums(c *gin.Context, p AlbumsParams) {
	rows, e := h.library.Queries.Albums(c.Request.Context(), p.Artist)
	opts := make([]Option, len(rows))
	for i, v := range rows {
		opts[i] = Option{Id: v.ID, Name: v.Name}
	}
	respond(c, 200, opts, e)
}
func (h handler) AddArtist(c *gin.Context) {
	var req Name
	if !bind(c, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	id, e := h.library.AddArtist(c.Request.Context(), name)
	respond(c, 201, Option{Id: id, Name: name}, e)
}
func (h handler) AddAlbum(c *gin.Context) {
	var req NewAlbum
	if !bind(c, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	id, e := h.library.AddAlbum(c.Request.Context(), name, req.ArtistId)
	respond(c, 201, Option{Id: id, Name: name}, e)
}
func (h handler) Upload(c *gin.Context) {
	var req UploadRequest
	if !bind(c, &req) {
		return
	}
	id, url, e := h.media.Begin(c.Request.Context(), actor(c).ID, string(req.Kind), req.Size)
	respond(c, 201, Ticket{Id: id, Url: url}, e)
}
func (h handler) Complete(c *gin.Context, id string) {
	respond(c, 204, nil, h.media.Complete(c.Request.Context(), actor(c).ID, id))
}
func (h handler) UploadStatus(c *gin.Context, id string) {
	status, e := h.media.Status(c.Request.Context(), actor(c).ID, id)
	respond(c, 200, Status{Status: status}, e)
}
func (h handler) Draft(c *gin.Context) {
	var req DraftInput
	if !bind(c, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	lyrics := ""
	if req.Lyrics != nil {
		lyrics = *req.Lyrics
	}
	video := ""
	if req.Video != nil {
		video = *req.Video
	}
	id, e := h.library.Draft(c.Request.Context(), actor(c).ID, catalog.Draft{Name: name, Album: req.AlbumId, Audio: req.Audio, Cover: req.Cover, Lyrics: lyrics, Video: video, Downloadable: req.Downloadable != nil && *req.Downloadable})
	respond(c, 201, Option{Id: id, Name: name}, e)
}
func (h handler) Publish(c *gin.Context, id string) {
	respond(c, 204, nil, h.ops.Apply(c.Request.Context(), actor(c).ID, "publish", "", []string{id}))
}
func (h handler) songs(c *gin.Context, owner, q string, ids []string, f catalog.Search) {
	rows, e := h.library.Songs(c.Request.Context(), owner, q, ids, f)
	songs := make([]Song, len(rows))
	for i, v := range rows {
		songs[i] = Song{Liked: v.LikedSong.Valid, ArtistFollowed: v.FollowedArtist.Valid, Id: v.ID, Name: v.Name, Artist: v.Artist, Album: v.Album, ArtistId: v.ArtistID, AlbumId: v.AlbumID, Cover: v.Cover, DurationMs: int(v.DurationMs), Status: v.Status, Video: v.VideoID.Valid && (v.VideoVisible || owner != ""), Downloadable: v.Downloadable}
	}
	respond(c, 200, songs, e)
}
func (h handler) Search(c *gin.Context, p SearchParams) {
	q := ""
	if p.Q != nil {
		q = strings.TrimSpace(*p.Q)
	}
	var ids []string
	if p.Ids != nil {
		if len(*p.Ids) > 3299 {
			fail(c, platform.ErrInvalid)
			return
		}
		ids = strings.Split(*p.Ids, ",")
	}
	f := catalog.Search{Viewer: actor(c).ID}
	if p.Field != nil {
		f.Field = string(*p.Field)
	}
	if p.Artist != nil {
		f.Artist = *p.Artist
	}
	if p.Album != nil {
		f.Album = *p.Album
	}
	h.songs(c, "", q, ids, f)
}
func (h handler) Studio(c *gin.Context) { h.songs(c, actor(c).ID, "", nil, catalog.Search{}) }
func (h handler) Video(c *gin.Context, id string) {
	url, e := h.library.Video(c.Request.Context(), actor(c).ID, id)
	respond(c, 200, Grant{Url: url, ExpiresIn: 900}, e)
}
func (h handler) Download(c *gin.Context, id string) {
	if h.role != "listener" {
		fail(c, platform.ErrForbidden)
		return
	}
	url, e := h.library.Download(c.Request.Context(), id)
	respond(c, 200, Grant{Url: url, ExpiresIn: 60}, e)
}
func (h handler) Grant(c *gin.Context, id string) {
	url, lyrics, e := h.library.Grant(c.Request.Context(), actor(c).ID, id)
	respond(c, 200, Grant{Url: url, Lyrics: lyrics, ExpiresIn: 900}, e)
}
func (h handler) Queue(c *gin.Context) {
	q, e := h.queues.Get(c.Request.Context(), actor(c).ID)
	replyQueue(c, q, e)
}
func (h handler) SaveQueue(c *gin.Context) {
	var req Queue
	if !bind(c, &req) {
		return
	}
	q, e := h.queues.Save(c.Request.Context(), actor(c).ID, playback.Queue{IDs: req.Ids, Current: req.Current, Mode: string(req.Mode), Version: req.Version})
	replyQueue(c, q, e)
}
func replyQueue(c *gin.Context, q playback.Queue, e error) {
	respond(c, 200, Queue{Ids: q.IDs, Current: q.Current, Version: q.Version, Mode: QueueMode(q.Mode)}, e)
}
