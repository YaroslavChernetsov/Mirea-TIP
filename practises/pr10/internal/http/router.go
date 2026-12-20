package httpapi

import (
	"net/http"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/middleware"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/platform/token"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/repo"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/web"
)

func Router(users *repo.Users, m *token.Manager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/login", middleware.Limit(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Password string }
		if !web.Decode(w, r, &in) {
			return
		}
		u, ok := users.Check(in.Email, in.Password)
		if !ok {
			web.Error(w, 401, "invalid credentials")
			return
		}
		pair, e := m.Issue(u)
		if e != nil {
			web.Error(w, 500, "signing error")
			return
		}
		web.JSON(w, 200, pair)
	}))
	mux.HandleFunc("POST /api/v1/refresh", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Refresh string }
		if !web.Decode(w, r, &in) {
			return
		}
		pair, e := m.Rotate(in.Refresh)
		if e != nil {
			web.Error(w, 401, "invalid refresh")
			return
		}
		web.JSON(w, 200, pair)
	})
	profile := func(w http.ResponseWriter, r *http.Request) {
		c := middleware.Claims(r)
		id := r.PathValue("id")
		if id == "" {
			id = c.Subject
		}
		if c.Role != "admin" && id != c.Subject {
			web.Error(w, 403, "not owner")
			return
		}
		u, ok := users.Find(id)
		if !ok {
			web.Error(w, 404, "unknown user")
			return
		}
		web.JSON(w, 200, u)
	}
	for _, path := range []string{"/me", "/users/{id}"} {
		mux.Handle("GET /api/v1"+path, middleware.AuthN(m, middleware.AuthZ(profile, "admin", "user")))
	}
	mux.Handle("GET /api/v1/admin/stats", middleware.AuthN(m, middleware.AuthZ(func(w http.ResponseWriter, r *http.Request) { web.JSON(w, 200, map[string]int{"users": 2}) }, "admin")))
	return middleware.Log(mux)
}
