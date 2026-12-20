package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/platform/token"
	"github.com/golang-jwt/jwt/v5"
)

func TestExpiredAccess(t *testing.T) {
	key := rand.Text() + rand.Text()
	claims := token.Claims{RegisteredClaims: jwt.RegisteredClaims{ID: rand.Text(), Subject: "2", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}, Kind: "access", Role: "user"}
	raw, e := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if e != nil {
		t.Fatal(e)
	}
	r := httptest.NewRequest("GET", "/api/v1/me", nil)
	r.Header.Set("Authorization", "Bearer "+raw)
	w := httptest.NewRecorder()
	Router(nil, token.New(key)).ServeHTTP(w, r)
	if w.Code != 401 || !json.Valid(w.Body.Bytes()) {
		t.Fatal(w.Code, w.Body)
	}
}
