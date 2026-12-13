package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/transport"
	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := app.Open()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var sites []*http.Server
	for port, admin := range map[string]bool{"8082": false, "8083": true} {
		srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: transport.Router(r, admin), ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
		sites = append(sites, srv)
		go func() {
			if e := srv.ListenAndServe(); e != nil && !errors.Is(e, http.ErrServerClosed) {
				log.Fatal(e)
			}
		}()
	}
	<-ctx.Done()
	closing, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	for _, site := range sites {
		if err := site.Shutdown(closing); err != nil {
			log.Print(err)
		}
	}
}
