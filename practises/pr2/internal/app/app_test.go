package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestRouter(t *testing.T) {
	for path, want := range map[string]int{"/": 200, "/ping": 200, "/fail": 400, "/other": 404} {
		r := httptest.NewRequest("GET", path, nil)
		if path == "/ping" {
			r.Header.Set("X-Request-Id", "demo-123")
		}
		w := httptest.NewRecorder()
		Router().ServeHTTP(w, r)
		id := w.Header().Get("X-Request-Id")
		if w.Code != want || id == "" || path == "/ping" && id != "demo-123" {
			t.Fatal(path, w.Code, id)
		}
		if path != "/" && !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Body)
		}
	}
}
