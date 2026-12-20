package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRoutes(t *testing.T) {
	h := routes()
	var prev string
	for _, path := range []string{"/hello", "/user", "/user", "/health"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		if path == "/hello" {
			if w.Body.String() != "Hello, world!\n" {
				t.Fatal(w.Body)
			}
			continue
		}
		var data map[string]string
		if w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &data) != nil {
			t.Fatal(w.Body)
		}
		if path == "/user" {
			if uuid.Validate(data["id"]) != nil || data["id"] == prev || data["name"] != "Gopher" {
				t.Fatal(data)
			}
			prev = data["id"]
		} else if _, err := time.Parse(time.RFC3339, data["time"]); err != nil || data["status"] != "ok" {
			t.Fatal(data)
		}
	}
}
