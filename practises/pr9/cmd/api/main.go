package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/http/handlers"
	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/repo"
)

func main() {
	cost := 12
	if v := os.Getenv("BCRYPT_COST"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 10 || n > 14 {
			log.Fatal("BCRYPT_COST: 10..14")
		}
		cost = n
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	users, e := repo.Open(ctx, os.Getenv("DB_DSN"))
	if e != nil {
		log.Fatal("database setup failed")
	}
	defer users.DB.Close()
	h := handlers.Auth{Users: users, Cost: cost}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/login", h.Login)
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: http.TimeoutHandler(mux, 8*time.Second, "timeout"), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", addr)
	log.Fatal(srv.ListenAndServe())
}
