package notes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"
)

func (s *Store) Router() http.Handler {
	mux := http.NewServeMux()
	for _, base := range []string{"/notes", "/api/v1/notes"} {
		mux.HandleFunc("GET "+base, s.list)
		mux.HandleFunc("GET "+base+"/{id}", func(w http.ResponseWriter, r *http.Request) {
			id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
			if e != nil || id < 1 {
				http.Error(w, "invalid id", 400)
				return
			}
			n, e := s.Get(r.Context(), id)
			respond(w, n, e)
		})
	}
	return http.TimeoutHandler(mux, 10*time.Second, "timeout")
}
func (s *Store) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var offset int
	var id int64
	var ts time.Time
	var e error
	if q.Has("after") || q.Has("time") {
		id, e = strconv.ParseInt(q.Get("after"), 10, 64)
		if e != nil || id < 1 || q.Has("offset") {
			http.Error(w, "invalid cursor", 400)
			return
		}
		ts, e = time.Parse(time.RFC3339Nano, q.Get("time"))
	} else if q.Has("offset") {
		offset, e = strconv.Atoi(q.Get("offset"))
	}
	if e != nil || offset < 0 {
		http.Error(w, "invalid page", 400)
		return
	}
	items, e := s.List(r.Context(), offset, ts, id)
	respond(w, items, e)
}
func respond(w http.ResponseWriter, v any, e error) {
	if errors.Is(e, sql.ErrNoRows) {
		http.Error(w, "not found", 404)
		return
	}
	if e != nil {
		http.Error(w, "query failed", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}
