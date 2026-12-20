package task

import (
	"fmt"
	"net/http"

	"github.com/Dilvi/Mirea-TIP/practises/pr4/internal/middleware"
	"github.com/Dilvi/Mirea-TIP/practises/pr4/internal/web"
	"github.com/go-chi/chi/v5"
)

func (s *Store) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Log, middleware.CORS)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "OK") })
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { web.Error(w, 404, "not found") })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { web.Error(w, 405, "method not allowed") })
	for _, base := range []string{"/api/tasks", "/api/v1/tasks"} {
		r.Get(base, s.handle)
		r.Post(base, s.handle)
		r.Get(base+"/{id}", s.handle)
		r.Put(base+"/{id}", s.handle)
		r.Delete(base+"/{id}", s.handle)
	}
	return r
}
