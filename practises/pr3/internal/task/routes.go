package task

import (
	"net/http"

	"github.com/Dilvi/Mirea-TIP/practises/pr3/internal/middleware"
	"github.com/Dilvi/Mirea-TIP/practises/pr3/internal/web"
)

func (s *Store) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { web.JSON(w, 200, map[string]string{"status": "ok"}) })
	for _, pattern := range []string{"GET /tasks", "POST /tasks", "GET /tasks/{id}", "PATCH /tasks/{id}", "DELETE /tasks/{id}"} {
		mux.HandleFunc(pattern, s.handle)
	}
	for _, path := range []string{"/tasks", "/tasks/{id}"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) { web.Error(w, 405, "method not allowed") })
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { web.Error(w, 404, "not found") })
	return middleware.Log(middleware.CORS(mux))
}
