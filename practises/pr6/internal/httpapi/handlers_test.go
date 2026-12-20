package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidation(t *testing.T) {
	for path, body := range map[string]string{"/users": `{"email":"bad"}`, "/notes": `{"title":"  ","userId":1}`} {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		Router(nil).ServeHTTP(w, r)
		if w.Code != 400 || !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Code, w.Body)
		}
	}
}
