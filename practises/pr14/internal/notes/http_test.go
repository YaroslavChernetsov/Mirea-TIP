package notes

import (
	"net/http/httptest"
	"testing"
)

func TestBadRequests(t *testing.T) {
	for _, path := range []string{"/notes?offset=-1", "/notes?after=1", "/notes?time=bad", "/notes/0", "/notes?offset=1&after=3"} {
		r := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		new(Store).Router().ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatal(path, w.Code)
		}
	}
}
