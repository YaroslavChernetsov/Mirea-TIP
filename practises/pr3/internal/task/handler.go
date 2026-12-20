package task

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Dilvi/Mirea-TIP/practises/pr3/internal/web"
)

func (s *Store) handle(w http.ResponseWriter, r *http.Request) {
	var id int64
	if raw := r.PathValue("id"); raw != "" {
		v, e := strconv.ParseInt(raw, 10, 64)
		if e != nil || v <= 0 {
			web.Error(w, 400, "invalid id")
			return
		}
		id = v
	}
	if r.Method == "GET" {
		if id == 0 {
			s.list(w, r)
			return
		}
		t, ok := s.Get(id)
		if !ok {
			web.Error(w, 404, ErrMissing.Error())
			return
		}
		web.JSON(w, 200, t)
		return
	}
	var in struct {
		Title *string
		Done  *bool
	}
	if r.Method != "DELETE" {
		if !web.Decode(w, r, &in) {
			return
		}
		if r.Method == "PATCH" && in.Done == nil && in.Title == nil {
			web.Error(w, 400, "empty patch")
			return
		}
		if in.Title != nil || r.Method != "PATCH" {
			title := ""
			if in.Title != nil {
				title = strings.TrimSpace(*in.Title)
			}
			if n := utf8.RuneCountInString(title); n < 3 || n > 140 {
				web.Error(w, 422, "title: 3..140")
				return
			}
			in.Title = &title
		}
	}
	title := ""
	if in.Title != nil {
		title = *in.Title
	}
	t, err := s.Change(id, title, in.Done, r.Method == "DELETE")
	if errors.Is(err, ErrMissing) {
		web.Error(w, 404, err.Error())
		return
	}
	if err != nil {
		web.Error(w, 500, "storage error")
		return
	}
	switch r.Method {
	case "DELETE":
		w.WriteHeader(204)
	case "POST":
		web.JSON(w, 201, t)
	default:
		web.JSON(w, 200, t)
	}
}
func (s *Store) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	web.JSON(w, 200, s.List(q.Get("q"), nil))
}
