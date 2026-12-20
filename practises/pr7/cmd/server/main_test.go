package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr7/internal/cache"
)

func TestMissingKeyParam(t *testing.T) {
	for _, path := range []string{"/get", "/set?key=x", "/ttl"} {
		w := httptest.NewRecorder()
		routes(nil).ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Fatal(path, w.Code)
		}
	}
}
func TestExpiration(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("set REDIS_ADDR")
	}
	c := cache.New(addr)
	defer c.Close()
	ctx := t.Context()
	k := fmt.Sprintf("pr7:%d", time.Now().UnixNano())
	if e := c.Set(ctx, k, "hello", 200*time.Millisecond); e != nil {
		t.Fatal(e)
	}
	if v, e := c.Get(ctx, k); v != "hello" || e != nil {
		t.Fatal(v, e)
	}
	time.Sleep(350 * time.Millisecond)
	w := httptest.NewRecorder()
	routes(c).ServeHTTP(w, httptest.NewRequest("GET", "/get?key="+k, nil))
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}
