package community

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/Pavio6/JM_music/server/internal/platform/storage"
)

func TestPictureStaging(t *testing.T) {
	if os.Getenv("JM_LOCAL_TEST") != "1" {
		t.Skip("requires the local stack")
	}
	r := app.Open()
	defer r.DB.Close()
	defer r.Cache.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	// Keep the cleanup fixture on one connection, invisible to the running worker.
	r.DB.SetMaxOpenConns(1)
	r.DB.SetConnMaxLifetime(0)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := r.DB.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"inbox_uploads", "messages", "inbox_clocks", "inbox_events"} {
		exec("CREATE TEMPORARY TABLE fixture LIKE " + table)
		exec("ALTER TABLE fixture RENAME TO " + table)
	}
	sender, peer, id := platform.ID(), platform.ID(), platform.ID()
	for _, user := range []string{sender, peer} {
		exec(`INSERT INTO accounts(id,role,name,password_hash,discoverable,inbox) VALUES(?,'listener',?,'',TRUE,TRUE)`, user, "fixture_"+user)
		defer r.DB.Exec(`DELETE FROM accounts WHERE id=? AND name=?`, user, "fixture_"+user)
	}
	var puts atomic.Int32
	paths := make(chan string, 8)
	deleted := make(chan string, 8)
	var rejectDelete atomic.Bool
	rejectDelete.Store(true)
	release := make(chan struct{})
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.DB.Stats().InUse != 0 {
			t.Error("held a database connection during S3 I/O")
		}
		switch req.Method {
		case http.MethodPut:
			n := puts.Add(1)
			paths <- strings.TrimPrefix(req.URL.Path, "/fixture/")
			if n == 1 {
				select {
				case <-release:
				case <-ctx.Done():
				}
			}
		case http.MethodDelete:
			if rejectDelete.Swap(false) {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			deleted <- strings.TrimPrefix(req.URL.Path, "/fixture/")
		default:
			t.Errorf("unexpected method %s", req.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer endpoint.Close()
	defer cancel()
	s := Service{DB: r.DB, Objects: storage.New("fixture", "us-east-1", endpoint.URL, endpoint.URL, "test", "test")}
	send := func() error { return s.Send(ctx, sender, peer, id, "", []byte("synthetic")) }
	result := make(chan error, 1)
	go func() { result <- send() }()
	var abandoned string
	select {
	case abandoned = <-paths:
	case err := <-result:
		t.Fatalf("upload did not start: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	exec("UPDATE accounts SET inbox=FALSE WHERE id=?", peer)
	close(release)
	if err := <-result; !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("expected permission recheck: %v", err)
	}
	if err := send(); !errors.Is(err, platform.ErrForbidden) || puts.Load() != 1 {
		t.Fatal("uploaded without permission", err)
	}
	exec("UPDATE accounts SET inbox=TRUE WHERE id=?", peer)
	// Force an event failure after insertion and marker removal; rollback must restore the marker.
	exec(`INSERT INTO inbox_clocks VALUES(?,9223372036854775807)`, peer)
	if err := send(); err == nil {
		t.Fatal("expected event rollback")
	}
	var rolledBack string
	select {
	case rolledBack = <-paths:
	default:
		t.Fatal("expected staged object")
	}
	exec(`DELETE FROM inbox_clocks WHERE owner_id=?`, peer)
	if err := send(); err != nil {
		t.Fatal(err)
	}
	var committed string
	select {
	case committed = <-paths:
	default:
		t.Fatal("missing upload after rollback")
	}
	if err := send(); err != nil || puts.Load() != 3 {
		t.Fatal("retry uploaded again", err)
	}
	var count int
	if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM inbox_events WHERE owner_id IN (?,?)`, sender, peer).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
	exec(`UPDATE inbox_uploads SET retry_at=UTC_TIMESTAMP(6) WHERE object_key IN (?,?,?)`, abandoned, rolledBack, committed)
	if err := s.discardUpload(ctx, abandoned); err == nil {
		t.Fatal("expected a failed storage delete")
	}
	if err := s.discardUpload(ctx, abandoned); err != nil || len(deleted) != 0 {
		t.Fatal("cleanup did not respect retry delay", err)
	}
	exec(`UPDATE inbox_uploads SET retry_at=UTC_TIMESTAMP(6) WHERE object_key=? AND discard`, abandoned)
	for _, path := range []string{committed, abandoned, rolledBack, rolledBack} {
		if err := s.discardUpload(ctx, path); err != nil {
			t.Fatal(err)
		}
	}
	if len(deleted) != 2 || <-deleted != abandoned || <-deleted != rolledBack {
		t.Fatal("cleanup must delete only uncommitted uploads, once each")
	}
	if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE id=? AND picture_key=?`, id, committed).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
