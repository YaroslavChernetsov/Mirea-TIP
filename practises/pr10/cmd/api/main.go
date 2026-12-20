package main

import (
	"log"
	"net/http"
	"os"
	"time"

	httpapi "github.com/Dilvi/Mirea-TIP/practises/pr10/internal/http"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/platform/token"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/repo"
)

func main() {
	key := os.Getenv("JWT_SECRET")
	if len(key) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 bytes")
	}
	users, e := repo.New(os.Getenv("ADMIN_PASSWORD"), os.Getenv("USER_PASSWORD"))
	if e != nil {
		log.Fatal(e)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := http.Server{Addr: "127.0.0.1:" + port, Handler: httpapi.Router(users, token.New(key)), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
