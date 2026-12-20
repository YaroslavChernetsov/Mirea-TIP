package app

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr2/internal/app/handlers"
	"github.com/Dilvi/Mirea-TIP/practises/pr2/utils"
)

func Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handlers.Home)
	mux.HandleFunc("GET /ping", handlers.Ping)
	mux.HandleFunc("GET /fail", handlers.Fail)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { utils.WriteErr(w, 404, "not_found") })
	return utils.LogRequest(mux)
}
func Run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	s := http.Server{Addr: "127.0.0.1:" + port, Handler: Router(), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", s.Addr)
	return s.ListenAndServe()
}
