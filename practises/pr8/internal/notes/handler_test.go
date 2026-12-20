package notes

import (
	"net/http/httptest"
	"testing"
)

func TestParameters(t *testing.T) {
	for _, path := range []string{"/xyz", "?skip=-1", "?limit=201", "?after=bad"} {
		w := httptest.NewRecorder()
		new(Repo).Router().ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/notes"+path, nil))
		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
}
