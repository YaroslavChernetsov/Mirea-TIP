package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/db"
	httpapi "github.com/Dilvi/Mirea-TIP/practises/pr16/internal/http"
	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/repo"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("set DB_DSN")
	}
	d, e := sql.Open("pgx", dsn)
	if e != nil {
		log.Fatal("invalid configuration")
	}
	defer d.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if e = db.Migrate(ctx, d); e != nil {
		log.Fatal("migration failed")
	}
	mux := httpapi.Router(service.New(repo.Postgres{DB: d}))
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: http.TimeoutHandler(mux, 5*time.Second, "timeout"), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", addr)
	log.Fatal(srv.ListenAndServe())
}
