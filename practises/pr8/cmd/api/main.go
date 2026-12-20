package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr8/internal/db"
	"github.com/Dilvi/Mirea-TIP/practises/pr8/internal/notes"
)

func env(name, def string) string {
	if s := os.Getenv(name); s != "" {
		return s
	}
	return def
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	c, e := db.Connect(ctx, env("MONGO_URI", "mongodb://127.0.0.1:27088"))
	if e != nil {
		log.Fatal("MongoDB connection failed")
	}
	defer c.Disconnect(context.Background())
	repo, e := notes.Open(ctx, c.Database(env("MONGO_DB", "pz8")))
	if e != nil {
		log.Fatal("index creation failed")
	}
	srv := http.Server{Addr: env("APP_ADDR", "127.0.0.1:8080"), Handler: repo.Router(), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", srv.Addr)
	if e = srv.ListenAndServe(); e != nil {
		log.Print(e)
	}
}
