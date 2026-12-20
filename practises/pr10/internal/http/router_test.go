package httpapi

import (
	"crypto/rand"
	"net/http/httptest"
	"testing"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/platform/token"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/repo"
)

func TestAccess(t *testing.T) {
	users, e := repo.New(rand.Text(), rand.Text())
	if e != nil {
		t.Fatal(e)
	}
	m := token.New(rand.Text() + rand.Text())
	h := Router(users, m)
	for _, tc := range []struct {
		id, path string
		code     int
	}{{"1", "/admin/stats", 200}, {"2", "/admin/stats", 403}, {"2", "/users/1", 403}, {"2", "/users/2", 200}, {"", "/me", 401}} {
		r := httptest.NewRequest("GET", "/api/v1"+tc.path, nil)
		if u, ok := users.Find(tc.id); ok {
			p, e := m.Issue(u)
			if e != nil {
				t.Fatal(e)
			}
			r.Header.Set("Authorization", "Bearer "+p.Access)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
	for i := 1; i <= 6; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/login", nil))
		if (i == 6) != (w.Code == 429) {
			t.Fatal(i, w.Code)
		}
	}
}
