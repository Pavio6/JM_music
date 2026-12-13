package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var accountName = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)
var challengeID = regexp.MustCompile(`^[a-f0-9]{32}$`)

func goodPassword(password string) bool {
	return utf8.RuneCountInString(strings.TrimSpace(password)) >= 12 && len(password) <= 72
}

func (s Service) Limit(ctx context.Context, key string, max int64) error {
	// Expire the first increment atomically so interrupted requests cannot lock out an account.
	n, e := s.Cache.Eval(ctx, `local n=redis.call('INCR',KEYS[1]); if n==1 then redis.call('EXPIRE',KEYS[1],60) end; return n`, []string{"jm:" + key}).Int64()
	if e != nil {
		return e
	}
	if n > max {
		return platform.ErrLimited
	}
	return nil
}
func (s Service) Challenge(ctx context.Context, ip string) (string, string, error) {
	if e := s.Limit(ctx, "challenge:"+ip, 15); e != nil {
		return "", "", e
	}
	number, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		return "", "", e
	}
	answer := fmt.Sprintf("%06d", number.Int64())
	id := platform.ID()
	img := image.NewGray(image.Rect(0, 0, 72, 20))
	d := font.Drawer{Dst: img, Src: image.White, Face: basicfont.Face7x13, Dot: fixed.P(12, 14)}
	d.DrawString(answer)
	var out bytes.Buffer
	if e = png.Encode(&out, img); e != nil {
		return "", "", e
	}
	if e = s.Cache.Set(ctx, "jm:signup:"+id, answer, 2*time.Minute).Err(); e != nil {
		return "", "", e
	}
	return id, "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}
func (s Service) Register(ctx context.Context, name, password, id, answer, ip string) error {
	if !accountName.MatchString(name) || !goodPassword(password) || !challengeID.MatchString(id) {
		return platform.ErrInvalid
	}
	if e := s.Limit(ctx, "register:"+ip, 10); e != nil {
		return e
	}
	expected, e := s.Cache.GetDel(ctx, "jm:signup:"+id).Result()
	if errors.Is(e, redis.Nil) {
		return platform.ErrInvalid
	}
	if e != nil {
		return e
	}
	if subtle.ConstantTimeCompare([]byte(answer), []byte(expected)) != 1 {
		return platform.ErrInvalid
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	_, e = s.DB.ExecContext(ctx, `INSERT INTO accounts(id,role,name,password_hash) VALUES(?,'listener',?,?)`, platform.ID(), name, hash)
	return e
}
func (s Service) Password(ctx context.Context, user Session, current, password string) error {
	if len(current) > 72 || current == password || !goodPassword(password) {
		return platform.ErrInvalid
	}
	if e := s.Limit(ctx, "change:"+user.ID, 5); e != nil {
		return e
	}
	var old []byte
	if e := s.DB.QueryRowContext(ctx, "SELECT password_hash FROM accounts WHERE id=? AND enabled", user.ID).Scan(&old); e != nil {
		return e
	}
	if bcrypt.CompareHashAndPassword(old, []byte(current)) != nil {
		return platform.ErrForbidden
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	// A concurrent change or administrative revocation must win over the old session.
	r, e := s.DB.ExecContext(ctx, "UPDATE accounts SET password_hash=?,session_epoch=session_epoch+1 WHERE id=? AND enabled AND session_epoch=? AND password_hash=?", hash, user.ID, user.Epoch, old)
	if e != nil {
		return e
	}
	if n, e := r.RowsAffected(); e != nil {
		return e
	} else if n != 1 {
		return platform.ErrConflict
	}
	return nil
}
