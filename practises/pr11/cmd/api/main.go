package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr11/internal/core/service"
	httpapi "github.com/Dilvi/Mirea-TIP/practises/pr11/internal/http"
	"github.com/Dilvi/Mirea-TIP/practises/pr11/internal/repo"
)

func main() {
	mux := httpapi.Router(service.New(repo.NewMemory()))
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", addr)
	log.Fatal(srv.ListenAndServe())
}
