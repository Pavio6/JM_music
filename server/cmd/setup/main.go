// Command setup creates the private bucket and seeds local accounts without resetting passwords.
package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/Pavio6/JM_music/server/internal/app"
	"github.com/Pavio6/JM_music/server/internal/platform"
	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	seed := flag.Bool("seed", false, "seed local test accounts")
	flag.Parse()
	r := app.Open()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	check(goose.SetDialect("mysql"))
	check(goose.UpContext(ctx, r.DB, "migrations"))
	for i := 0; ; i++ {
		err := r.Objects.Ensure(ctx)
		if err == nil {
			break
		}
		if i == 10 {
			log.Fatal(err)
		}
		time.Sleep(time.Second)
	}
	if !*seed {
		return
	}
	for name, env := range map[string]string{"admin": "ADMIN_PASSWORD", "listener": "LISTENER_PASSWORD", "second": "SECOND_PASSWORD", "auditor": "AUDITOR_PASSWORD"} {
		role := name
		if name == "second" {
			role = "listener"
		}
		if name == "auditor" {
			role = "admin"
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(app.Required(env)), bcrypt.DefaultCost)
		check(err)
		_, err = r.DB.ExecContext(ctx, `INSERT INTO accounts(id,name,role,password_hash,read_only) VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE id=id`, platform.ID(), name, role, hash, name == "auditor")
		check(err)
	}
}
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
