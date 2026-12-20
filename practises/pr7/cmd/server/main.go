package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr7/internal/cache"
	"github.com/redis/go-redis/v9"
)

func routes(c *cache.Cache) http.Handler {
	mux := http.NewServeMux()
	for _, route := range []string{"/set", "/get", "/ttl"} {
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			k := q.Get("key")
			if k == "" || route == "/set" && !q.Has("value") {
				http.Error(w, "missing parameter", 400)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			var err error
			var result string
			switch route {
			case "/set":
				err = c.Set(ctx, k, q.Get("value"), 10*time.Second)
				result = "OK"
			case "/get":
				result, err = c.Get(ctx, k)
			case "/ttl":
				var d time.Duration
				d, err = c.TTL(ctx, k)
				result = d.String()
				if d == -1 {
					result = "persistent"
				}
			}
			if errors.Is(err, redis.Nil) {
				http.Error(w, "key not found", 404)
				return
			}
			if err != nil {
				http.Error(w, "Redis unavailable", 503)
				return
			}
			fmt.Fprintln(w, result)
		})
	}
	return mux
}
func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:16387"
	}
	c := cache.New(addr)
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	bind := os.Getenv("APP_ADDR")
	if bind == "" {
		bind = "127.0.0.1:8080"
	}
	srv := http.Server{Addr: bind, Handler: routes(c), ReadHeaderTimeout: 5 * time.Second}
	log.Print("Redis PONG, listening on ", bind)
	log.Fatal(srv.ListenAndServe())
}
