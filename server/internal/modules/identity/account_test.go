package identity_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/modules/identity"
	"github.com/Pavio6/JM_music/server/internal/platform"
)

// The opt-in smoke suite uses only loopback services and a disposable identity.
func TestEnrollment(t *testing.T) {
	if os.Getenv("JM_LOCAL_TEST") != "1" {
		t.Skip("requires the local stack")
	}
	r := app.Open()
	defer r.DB.Close()
	defer r.Cache.Close()
	s := identity.Service{DB: r.DB, Cache: r.Cache}
	ctx := context.Background()
	name := "test_" + platform.ID()[:20]
	first := platform.ID()
	second := platform.ID()
	challenge := platform.ID()
	if e := r.Cache.Set(ctx, "jm:signup:"+challenge, "123456", time.Minute).Err(); e != nil {
		t.Fatal(e)
	}
	if e := s.Register(ctx, name, first, challenge, "123456", name); e != nil {
		t.Fatal(e)
	}
	defer r.DB.ExecContext(ctx, "DELETE FROM accounts WHERE name=? AND role='listener'", name)
	if e := s.Register(ctx, name, first, challenge, "123456", name); !errors.Is(e, platform.ErrInvalid) {
		t.Fatal("accepted replay")
	}
	token, user, e := s.Login(ctx, "listener", name, first, name)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Logout(ctx, "listener", token)
	if e = s.Password(ctx, user, first, strings.Repeat("x", 73)); !errors.Is(e, platform.ErrInvalid) {
		t.Fatal("accepted oversized password")
	}
	if e = s.Password(ctx, user, second, first+"1"); !errors.Is(e, platform.ErrForbidden) {
		t.Fatal("accepted incorrect password")
	}
	if e = s.Password(ctx, user, first, second); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Resolve(ctx, "listener", token); !errors.Is(e, platform.ErrAuth) {
		t.Fatal("old session remained valid")
	}
	token, _, e = s.Login(ctx, "listener", name, second, name)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Logout(ctx, "listener", token)
	if _, e = s.Resolve(ctx, "listener", token); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Resolve(ctx, "admin", token); !errors.Is(e, platform.ErrAuth) {
		t.Fatal("listener session accepted by Studio")
	}
	key := "jm:v1:listener:" + token
	ttl, e := r.Cache.TTL(ctx, key).Result()
	if e != nil || ttl < 8*time.Hour-time.Minute || ttl > 8*time.Hour {
		t.Fatalf("unexpected session TTL: %s (%v)", ttl, e)
	}
	if expired, err := r.Cache.Expire(ctx, key, 0).Result(); err != nil || !expired {
		t.Fatalf("could not expire disposable session: %v", err)
	}
	if _, e = s.Resolve(ctx, "listener", token); !errors.Is(e, platform.ErrAuth) {
		t.Fatal("expired session remained valid")
	}
}
