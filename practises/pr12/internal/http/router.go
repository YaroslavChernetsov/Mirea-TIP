package httpapi

import (
	"net/http"

	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/http/handlers"
)

func Router(s *service.Service) *http.ServeMux {
	mux := http.NewServeMux()
	h := handlers.Handler{Service: s}
	const base = "/api/v1/notes"
	mux.HandleFunc("POST "+base, h.Create)
	mux.HandleFunc("GET "+base, h.List)
	mux.HandleFunc("GET "+base+"/{id}", h.Get)
	mux.HandleFunc("PATCH "+base+"/{id}", h.Patch)
	mux.HandleFunc("DELETE "+base+"/{id}", h.Delete)
	return mux
}
