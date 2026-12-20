package utils

import (
	"crypto/rand"
	"log"
	"net/http"
)

func LogRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = rand.Text()
		}
		w.Header().Set("X-Request-Id", id)
		log.Printf("%s %s %s id=%q", r.Method, r.URL.Path, r.RemoteAddr, id)
		next.ServeHTTP(w, r)
	})
}
