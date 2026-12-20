package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr13/internal/work"
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	http.HandleFunc("GET /work", func(w http.ResponseWriter, r *http.Request) {
		mode := r.URL.Query().Get("mode")
		fn := work.Fib
		if mode == "fast" {
			fn = work.FibFast
		} else if mode != "" && mode != "slow" {
			http.Error(w, "mode=slow|fast", 400)
			return
		}
		start := time.Now()
		result := fn(38)
		elapsed := time.Since(start)
		fmt.Fprintf(w, "fib(38)=%d elapsed=%v\n", result, elapsed)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := http.Server{Addr: "127.0.0.1:" + port, ReadHeaderTimeout: 5 * time.Second}
	log.Print(srv.Addr, " /work /debug/pprof/")
	log.Fatal(srv.ListenAndServe())
}
