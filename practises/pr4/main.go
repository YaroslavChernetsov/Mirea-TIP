package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr4/internal/task"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	store, err := task.Open(os.Getenv("TASK_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Addr: "127.0.0.1:" + port, Handler: store.Router(), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Listening on ", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
