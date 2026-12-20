package task

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTasks(t *testing.T) {
	h := New().Router()
	for _, tc := range []struct {
		method, path, body string
		code               int
		part               string
	}{
		{"POST", "", "{", 400, "error"}, {"POST", "", `{"title":"ab"}`, 400, "error"},
		{"POST", "", `{"title":"чай"}`, 201, `"id":1`}, {"GET", "?q=no", "", 200, "[]"},
		{"GET", "/1", "", 200, "чай"}, {"PUT", "/1", `{"title":"новый","done":true}`, 200, `"done":true`},
		{"GET", "/bad", "", 400, "error"}, {"DELETE", "/1", "", 204, ""}, {"GET", "/1", "", 404, "error"},
	} {
		r := httptest.NewRequest(tc.method, "/api/tasks"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.part) || w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("%v: %d %s", tc, w.Code, w.Body)
		}
	}
}
