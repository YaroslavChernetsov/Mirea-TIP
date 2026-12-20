package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/core"
)

func TestRegisterValidation(t *testing.T) {
	for _, body := range []string{`{"email":"broken","password":"12345678"}`, `{"email":"me@example.org","password":"short"}`} {
		r := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		Auth{}.Register(w, r)
		if w.Code != 400 {
			t.Fatal(w.Code)
		}
	}
}
func TestNoHash(t *testing.T) {
	w := httptest.NewRecorder()
	success(w, 200, core.User{Hash: "hidden"})
	if strings.Contains(w.Body.String(), "hidden") {
		t.Fatal("hash disclosed")
	}
}
