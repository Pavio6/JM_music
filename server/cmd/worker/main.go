package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/modules/community"
	"github.com/Pavio6/JM_music/server/internal/modules/library"
	"github.com/Pavio6/JM_music/server/internal/modules/media"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	r := app.Open()
	go library.Service{DB: r.DB}.RunArchive(ctx)
	go community.Service{DB: r.DB, Objects: r.Objects}.RunUploadCleanup(ctx)
	s := media.Service{DB: r.DB, Objects: r.Objects}
	for ctx.Err() == nil {
		job, cancel := context.WithTimeout(ctx, 90*time.Second)
		err := s.Process(job)
		cancel()
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				slog.Error("media processing failed", "error", err)
			}
			time.Sleep(400 * time.Millisecond)
		}
	}
}
