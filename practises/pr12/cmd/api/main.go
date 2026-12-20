package main

import (
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/Dilvi/Mirea-TIP/practises/pr12/docs"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core/service"
	httpapi "github.com/Dilvi/Mirea-TIP/practises/pr12/internal/http"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/repo"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title Заметки
// @version 1.0
// @description Создание, поиск и редактирование заметок.
// @BasePath /api/v1
func main() {
	mux := httpapi.Router(service.New(repo.NewMemory()))
	mux.Handle("GET /docs/", httpSwagger.Handler(httpSwagger.URL("/docs/doc.json")))
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", addr)
	log.Fatal(srv.ListenAndServe())
}
