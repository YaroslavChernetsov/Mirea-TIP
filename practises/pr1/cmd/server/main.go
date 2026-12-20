package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

type user struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "Hello, world!") })
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) { respond(w, user{uuid.NewString(), "Gopher"}) })
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Print(r.Method, " ", r.URL.Path)
		mux.ServeHTTP(w, r)
	})
}
func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}
func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	srv := http.Server{Addr: "127.0.0.1:" + port, Handler: routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
