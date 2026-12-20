package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dilvi/Mirea-TIP/practises/pr11/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr11/internal/repo"
)

func TestCRUD(t *testing.T) {
	mux := Router(service.New(repo.NewMemory()))
	for _, tc := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"POST", "", `{"title":"  "}`, 400, "error"},
		{"POST", "", `{"title":"Plan","content":"one"}`, 201, `"id":1`},
		{"GET", "?q=pl&page=1&limit=1", "", 200, "Plan"},
		{"GET", "?page=2&limit=1", "", 200, "[]"},
		{"PATCH", "/1", `{"title":"Done"}`, 200, "one"},
		{"GET", "/1", "", 200, "Done"}, {"DELETE", "/1", "", 204, ""}, {"GET", "/1", "", 404, "error"},
	} {
		r := httptest.NewRequest(tc.method, "/api/v1/notes"+tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) || w.Code != 204 && !json.Valid(w.Body.Bytes()) {
			t.Fatal(tc, w.Code, w.Body)
		}
	}
}
