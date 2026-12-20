package task

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Dilvi/Mirea-TIP/practises/pr4/internal/web"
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
		if r.Method == "PUT" && in.Done == nil {
			v := false
			in.Done = &v
		}
		if in.Title == nil {
			web.Error(w, 400, "title required")
			return
		}
		title := strings.TrimSpace(*in.Title)
		if n := utf8.RuneCountInString(title); n < 3 || n > 100 {
			web.Error(w, 400, "title: 3..100")
			return
		}
		in.Title = &title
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
	var done *bool
	if q.Has("done") {
		v, err := strconv.ParseBool(q.Get("done"))
		if err != nil {
			web.Error(w, 400, "invalid done")
			return
		}
		done = &v
	}
	page, limit := 1, 10
	for name, target := range map[string]*int{"page": &page, "limit": &limit} {
		if q.Has(name) {
			v, e := strconv.Atoi(q.Get(name))
			if e != nil || v < 1 || v > 1000000 || name == "limit" && v > 100 {
				web.Error(w, 400, "invalid "+name)
				return
			}
			*target = v
		}
	}
	tasks := s.List(q.Get("q"), done)
	start := min(len(tasks), (page-1)*limit)
	web.JSON(w, 200, tasks[start:min(start+limit, len(tasks))])
}
