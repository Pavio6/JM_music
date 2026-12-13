package transport

import (
	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/gin-gonic/gin"
	"io"
)

func (h handler) Challenge(c *gin.Context) {
	id, url, e := h.auth.Challenge(c.Request.Context(), c.ClientIP())
	respond(c, 200, Ticket{Id: id, Url: url}, e)
}
func (h handler) Register(c *gin.Context) {
	var x Registration
	if bind(c, &x) {
		respond(c, 204, nil, h.auth.Register(c.Request.Context(), x.Name, x.Password, x.Challenge, x.Answer, c.ClientIP()))
	}
}
func (h handler) ChangePassword(c *gin.Context) {
	var x PasswordChange
	if !bind(c, &x) {
		return
	}
	e := h.auth.Password(c.Request.Context(), actor(c), x.Current, x.Password)
	if e == nil {
		h.cookie(c, "", -1)
	}
	respond(c, 204, nil, e)
}
func (h handler) picture(c *gin.Context) ([]byte, bool) {
	if e := h.auth.Limit(c.Request.Context(), "picture:"+actor(c).ID, 10); e != nil {
		fail(c, e)
		return nil, false
	}
	data, e := io.ReadAll(c.Request.Body)
	if e != nil || len(data) == 0 {
		fail(c, platform.ErrInvalid)
		return nil, false
	}
	return data, true
}
func (h handler) SetAvatar(c *gin.Context) {
	if data, ok := h.picture(c); ok {
		respond(c, 204, nil, h.media.SetAvatar(c.Request.Context(), actor(c).ID, data))
	}
}
func (h handler) Avatar(c *gin.Context, id string) {
	data, e := h.media.Avatar(c.Request.Context(), actor(c).ID, id)
	if e != nil {
		fail(c, e)
		return
	}
	c.Data(200, "image/jpeg", data)
}
