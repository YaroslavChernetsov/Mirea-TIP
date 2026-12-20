package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr6/internal/db"
	"github.com/Dilvi/Mirea-TIP/practises/pr6/internal/httpapi"
)

func main() {
	d, e := db.Open(os.Getenv("DB_DSN"))
	if e != nil {
		log.Fatal("database initialization failed")
	}
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: http.TimeoutHandler(httpapi.Router(d), 5*time.Second, "timeout"), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", addr)
	log.Fatal(srv.ListenAndServe())
}
