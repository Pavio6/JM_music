package library_test

import (
	"database/sql"
	"errors"
	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/modules/library"
	"os"
	"testing"
)

func TestArchiveReplay(t *testing.T) {
	if os.Getenv("JM_LOCAL_TEST") != "1" {
		t.Skip("requires the local stack")
	}
	r := app.Open()
	defer r.DB.Close()
	defer r.Cache.Close()
	// Session-local tables prevent the live worker from claiming the test days.
	conn, err := r.DB.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	exec := func(q string) {
		t.Helper()
		if _, e := conn.ExecContext(t.Context(), q); e != nil {
			t.Fatal(e)
		}
	}
	for _, table := range []string{"daily_plays", "pending_days", "media_plays", "listens"} {
		exec("CREATE TEMPORARY TABLE fixture LIKE " + table)
		exec("ALTER TABLE fixture RENAME TO " + table)
	}
	exec(`INSERT INTO listens(user_id,event_id,song_id,elapsed_ms,credited,started_at) VALUES ('u','1','a',12000,1,'2026-02-01 23:59:59'),('u','2','a',12000,1,'2026-02-02'),('u','3','a',10,0,'2026-02-02')`)
	exec(`INSERT INTO media_plays VALUES('u','4','video','a','2026-02-01'),('u','5','playlist','b','2026-02-01'),('u','6','playlist','b','2026-02-01')`)
	archive := func() error { return library.Archive(t.Context(), conn) }
	for range 2 {
		exec(`INSERT INTO pending_days VALUES('2026-02-01'),('2026-02-02')`)
		for range 2 {
			if e := archive(); e != nil {
				t.Fatal(e)
			}
		}
		if e := archive(); !errors.Is(e, sql.ErrNoRows) {
			t.Fatal(e)
		}
		var got string
		if e := conn.QueryRowContext(t.Context(), `SELECT GROUP_CONCAT(CONCAT(DAY(play_day),kind,plays) ORDER BY play_day,kind) FROM daily_plays`).Scan(&got); e != nil || got != "1playlist2,1song1,1video1,2song1" {
			t.Fatal(got, e)
		}
	}
}
