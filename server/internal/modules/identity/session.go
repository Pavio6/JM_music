// Package identity manages revocable, role-scoped sessions.
package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// Service validates credentials in MySQL and keeps opaque sessions in Redis.
type Service struct {
	DB    *sql.DB
	Cache *redis.Client
}

// Session never leaves the server; the browser gets only a cookie and CSRF token.
type Session struct {
	ID, Name, Role, CSRF string
	Epoch                int64
	ReadOnly             bool
}

func key(role, token string) string { return "jm:v1:" + role + ":" + token }

// Login limits attempts before doing the expensive password check.
func (s Service) Login(ctx context.Context, role, name, password, ip string) (string, Session, error) {
	var user Session
	var hash []byte
	rate := "jm:login:" + role + ":" + ip
	// Increment and expiry must be atomic so interrupted requests cannot lock out a site indefinitely.
	n, err := s.Cache.Eval(ctx, `local n=redis.call('INCR',KEYS[1]); if n==1 then redis.call('EXPIRE',KEYS[1],60) end; return n`, []string{rate}).Int64()
	if err != nil {
		return "", user, err
	}
	if n > 20 {
		return "", user, platform.ErrLimited
	}
	err = s.DB.QueryRowContext(ctx, "SELECT id,name,role,password_hash,session_epoch,read_only FROM accounts WHERE role=? AND name=? AND enabled=1", role, name).Scan(&user.ID, &user.Name, &user.Role, &hash, &user.Epoch, &user.ReadOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return "", user, platform.ErrAuth
	}
	if err != nil {
		return "", user, err
	}
	if len(password) > 72 || bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return "", user, platform.ErrAuth
	}
	user.CSRF = platform.ID()
	token := platform.ID() + platform.ID()
	data, err := json.Marshal(user)
	if err != nil {
		return "", user, err
	}
	return token, user, s.Cache.Set(ctx, key(role, token), data, 8*time.Hour).Err()
}

// Resolve rechecks account status even when the cached session is still valid.
func (s Service) Resolve(ctx context.Context, role, token string) (Session, error) {
	var user Session
	if len(token) != 64 {
		return user, platform.ErrAuth
	}
	data, err := s.Cache.Get(ctx, key(role, token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return user, platform.ErrAuth
	}
	if err != nil {
		return user, err
	}
	if json.Unmarshal(data, &user) != nil || user.Role != role {
		return Session{}, platform.ErrAuth
	}
	var enabled bool
	err = s.DB.QueryRowContext(ctx, "SELECT enabled,read_only FROM accounts WHERE id=? AND role=? AND session_epoch=?", user.ID, role, user.Epoch).Scan(&enabled, &user.ReadOnly)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !enabled {
		return Session{}, platform.ErrAuth
	}
	return user, err
}

// Logout invalidates the server-side session immediately.
func (s Service) Logout(ctx context.Context, role, token string) error {
	return s.Cache.Del(ctx, key(role, token)).Err()
}
