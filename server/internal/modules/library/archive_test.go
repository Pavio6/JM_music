package library

import (
	"database/sql"
	"errors"
	"github.com/Pavio6/JM_music/server/internal/app"
	"os"
	"testing"
	"time"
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
	for _, table := range []string{"daily_plays", "pending_days", "media_plays", "listens", "listen_days"} {
		exec("CREATE TEMPORARY TABLE fixture LIKE " + table)
		exec("ALTER TABLE fixture RENAME TO " + table)
	}
	exec(`INSERT INTO listens(user_id,event_id,song_id,elapsed_ms,credited,started_at) VALUES ('u','1','a',12000,1,'2026-02-01 23:59:59'),('u','2','a',12000,1,'2026-02-02'),('u','3','a',10,0,'2026-02-02')`)
	exec(`INSERT INTO media_plays VALUES('u','4','video','a','2026-02-01'),('u','5','playlist','b','2026-02-01'),('u','6','playlist','b','2026-02-01')`)
	archive := func() error { return Archive(t.Context(), conn) }
	midnight := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	// The threshold is crossed on day two, but there is still only one play, on day one.
	for _, report := range []struct{ seconds, ms int }{{-5, 10000}, {15, 30000}, {16, 30000}, {18, 20000}, {65, 35000}} {
		tx, e := conn.BeginTx(t.Context(), nil)
		if e != nil {
			t.Fatal(e)
		}
		if e = recordListen(t.Context(), tx, "u", "cross", "a", report.ms, report.ms >= 30000, midnight.Add(time.Duration(report.seconds)*time.Second)); e != nil {
			tx.Rollback()
			t.Fatal(e)
		}
		if e = tx.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	var split string
	if e := conn.QueryRowContext(t.Context(), `SELECT GROUP_CONCAT(elapsed_ms ORDER BY play_day) FROM listen_days WHERE event_id='cross'`).Scan(&split); e != nil || split != "15000,20000" {
		t.Fatal(split, e)
	}
	if e := archive(); e != nil {
		t.Fatal(e)
	}
	if e := archive(); !errors.Is(e, sql.ErrNoRows) {
		t.Fatalf("unexpected pending day: %v", e)
	}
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
		if e := conn.QueryRowContext(t.Context(), `SELECT GROUP_CONCAT(CONCAT(DAY(play_day),kind,plays) ORDER BY play_day,kind) FROM daily_plays`).Scan(&got); e != nil || got != "1playlist2,1song2,1video1,2song1" {
			t.Fatal(got, e)
		}
	}
}
