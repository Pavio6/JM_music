// Package app wires local service dependencies.
package app

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/Pavio6/JM_music/server/internal/platform/storage"
	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

// Resources are process-scoped, not shared global state.
type Resources struct {
	DB      *sql.DB
	Cache   *redis.Client
	Objects *storage.Bucket
}

// Required fails before serving traffic if credentials are missing.
func Required(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatal("missing ", key)
	}
	return v
}

// Open connects to loopback-only development services.
func Open() Resources {
	cfg := mysql.NewConfig()
	cfg.User = "music"
	cfg.Passwd = Required("MYSQL_PASSWORD")
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:13306"
	cfg.DBName = "music"
	cfg.ParseTime = true
	cfg.Timeout = 4 * time.Second
	db, e := sql.Open("mysql", cfg.FormatDSN())
	if e != nil {
		log.Fatal(e)
	}
	db.SetMaxOpenConns(16)
	db.SetConnMaxLifetime(3 * time.Minute)
	cache := redis.NewClient(&redis.Options{Addr: "127.0.0.1:16379"})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if e = db.PingContext(ctx); e != nil {
		log.Fatal(e)
	}
	if e = cache.Ping(ctx).Err(); e != nil {
		log.Fatal(e)
	}
	return Resources{db, cache, storage.New(Required("S3_BUCKET"), Required("S3_REGION"), Required("S3_ENDPOINT"), Required("S3_PUBLIC_ENDPOINT"), Required("S3_ACCESS_KEY_ID"), Required("S3_SECRET_ACCESS_KEY"))}
}
