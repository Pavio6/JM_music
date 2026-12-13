package transport

import (
	"context"
	"github.com/Pavio6/JM_music/server/internal/modules/community"
	"github.com/Pavio6/JM_music/server/internal/modules/media"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"math"
	"time"
)

func (h handler) Community(c *gin.Context) {
	people, items, e := h.social.Directory(c.Request.Context(), actor(c).ID)
	if e != nil {
		fail(c, e)
		return
	}
	out := Community{People: []Profile{}, Feedback: []Feedback{}}
	keys := make([]string, len(people))
	for i, p := range people {
		keys[i] = "jm:online:" + p.ID
	}
	presence, e := h.auth.Cache.MGet(c.Request.Context(), keys...).Result()
	if e != nil {
		fail(c, e)
		return
	}
	for i, x := range people {
		p := Profile{ShowFollowers: x.ShowFollowers, ShowFollowing: x.ShowFollowing, ShowPlaylists: x.ShowPlaylists, Online: x.Public && presence[i] != nil, Avatar: x.Avatar, Id: x.ID, Alias: x.Alias, Bio: x.Bio, Public: x.Public, Inbox: x.Inbox, Following: x.Following, Follower: x.Follower, Unread: x.Unread}
		if i == 0 {
			out.Me = p
		} else {
			out.People = append(out.People, p)
		}
	}
	for _, x := range items {
		out.Feedback = append(out.Feedback, Feedback{Id: x.ID, Text: x.Text, Reply: x.Reply})
	}
	c.JSON(200, out)
}
func (h handler) ProfileLinks(c *gin.Context, id string, section ProfileLinksParamsSection) {
	links, e := h.social.Links(c.Request.Context(), actor(c).ID, id, string(section))
	out := make([]Option, len(links))
	for i, x := range links {
		out[i] = Option{Id: x.ID, Name: x.Name}
	}
	respond(c, 200, out, e)
}
func (h handler) SaveProfile(c *gin.Context) {
	var x ProfileInput
	if bind(c, &x) {
		respond(c, 204, nil, h.social.Profile(c.Request.Context(), actor(c).ID, community.Profile{Alias: x.Alias, Bio: x.Bio, Public: x.Public, Inbox: x.Inbox, ShowFollowers: x.ShowFollowers, ShowFollowing: x.ShowFollowing, ShowPlaylists: x.ShowPlaylists}))
	}
}
func (h handler) Follow(c *gin.Context, id string) {
	respond(c, 204, nil, h.social.Follow(c.Request.Context(), actor(c).ID, id, true))
}
func (h handler) Unfollow(c *gin.Context, id string) {
	respond(c, 204, nil, h.social.Follow(c.Request.Context(), actor(c).ID, id, false))
}
func (h handler) SaveFeedback(c *gin.Context, id string) {
	var x TextInput
	if bind(c, &x) {
		respond(c, 204, nil, h.social.Feedback(c.Request.Context(), actor(c).ID, id, x.Text, false))
	}
}
func (h handler) DeleteFeedback(c *gin.Context, id string) {
	respond(c, 204, nil, h.social.Feedback(c.Request.Context(), actor(c).ID, id, "", true))
}
func before(cursor *int64) int64 {
	if cursor == nil {
		return math.MaxInt64
	}
	return *cursor
}
func (h handler) Comments(c *gin.Context, id string, p CommentsParams) {
	items, e := h.social.Comments(c.Request.Context(), actor(c).ID, id, before(p.Before))
	out := make([]Comment, len(items))
	for i, x := range items {
		out[i] = Comment{Id: x.ID, Seq: x.Seq, Author: x.Author, Parent: x.Parent, Text: x.Text, Likes: x.Likes, Liked: x.Liked}
	}
	respond(c, 200, out, e)
}
func (h handler) Comment(c *gin.Context, id string) {
	var x CommentInput
	if bind(c, &x) {
		respond(c, 204, nil, h.social.Comment(c.Request.Context(), actor(c).ID, id, x.Parent, x.Text))
	}
}
func (h handler) LikeComment(c *gin.Context, id string) {
	respond(c, 204, nil, h.social.Like(c.Request.Context(), actor(c).ID, id, true))
}
func (h handler) UnlikeComment(c *gin.Context, id string) {
	respond(c, 204, nil, h.social.Like(c.Request.Context(), actor(c).ID, id, false))
}
func (h handler) Messages(c *gin.Context, id string, p MessagesParams) {
	items, e := h.social.Messages(c.Request.Context(), actor(c).ID, id, before(p.Before))
	out := make([]Message, len(items))
	for i, x := range items {
		out[i] = Message{Picture: x.Picture, Id: x.ID, Seq: x.Seq, Text: x.Text, Mine: x.Mine, Recalled: x.Recalled, Read: x.Read}
	}
	respond(c, 200, out, e)
}
func (h handler) SendMessage(c *gin.Context, id string) {
	var x MessageInput
	if !bind(c, &x) {
		return
	}
	ctx := c.Request.Context()
	user := actor(c).ID
	if e := h.auth.Limit(ctx, "send:"+user, 60); e != nil {
		fail(c, e)
		return
	}
	h.notify(c, id, h.social.Send(ctx, user, id, x.Id, x.Text, nil))
}
func (h handler) RecallMessage(c *gin.Context, id string) {
	peer, e := h.social.Mark(c.Request.Context(), actor(c).ID, id, true)
	h.notify(c, peer, e)
}
func (h handler) ReadMessage(c *gin.Context, id string) {
	peer, e := h.social.Mark(c.Request.Context(), actor(c).ID, id, false)
	h.notify(c, peer, e)
}
func (h handler) ClearConversation(c *gin.Context, id string) {
	h.notify(c, "", h.social.Clear(c.Request.Context(), actor(c).ID, id))
}
func (h handler) notify(c *gin.Context, peer string, e error) {
	// Redis is only a wake-up signal. Database commits remain authoritative on reconnect.
	if e == nil {
		for _, user := range []string{peer, actor(c).ID} {
			if user != "" {
				h.auth.Cache.Publish(c.Request.Context(), "jm:inbox:"+user, "refresh")
			}
		}
	}
	respond(c, 204, nil, e)
}
func (h handler) SendPicture(c *gin.Context, peer, id string) {
	data, ok := h.picture(c)
	if !ok {
		return
	}
	img, e := media.Picture(data, 1280)
	if e != nil {
		fail(c, e)
		return
	}
	h.notify(c, peer, h.social.Send(c.Request.Context(), actor(c).ID, peer, id, "", img))
}
func (h handler) Picture(c *gin.Context, id string) {
	img, e := h.social.Picture(c.Request.Context(), actor(c).ID, id)
	if e != nil {
		fail(c, e)
		return
	}
	c.Data(200, "image/jpeg", img)
}
func (h handler) InboxChanges(c *gin.Context, p InboxChangesParams) {
	events, e := h.social.Changes(c.Request.Context(), actor(c).ID, p.After)
	out := make([]InboxEvent, len(events))
	for i, x := range events {
		out[i] = InboxEvent{Revision: x.Revision, Kind: x.Kind}
	}
	respond(c, 200, out, e)
}
func (h handler) Events(c *gin.Context) {
	token, _ := c.Cookie("jm_listener")
	conn, e := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{OriginPatterns: []string{"127.0.0.1:5173"}})
	if e != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(c.Request.Context())
	sub := h.auth.Cache.Subscribe(ctx, "jm:inbox:"+actor(c).ID)
	defer sub.Close()
	if _, e = sub.Receive(ctx); e != nil {
		return
	}
	events := sub.Channel()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		check, cancel := context.WithTimeout(ctx, 4*time.Second)
		_, e = h.auth.Resolve(check, h.role, token)
		if e == nil {
			h.auth.Cache.Set(check, "jm:online:"+actor(c).ID, "1", 35*time.Second)
			e = conn.Write(check, websocket.MessageText, []byte("refresh"))
		}
		cancel()
		if e != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case _, ok := <-events:
			if !ok {
				return
			}
		case <-ticker.C:
		}
	}
}
