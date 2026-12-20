package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Dilvi/Mirea-TIP/practises/pr12/docs"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/repo"
)

func TestSwagger(t *testing.T) {
	var spec struct {
		Swagger, BasePath string
		Paths             map[string]map[string]struct{ Responses map[string]any }
	}
	if e := json.Unmarshal([]byte(docs.SwaggerInfo.ReadDoc()), &spec); e != nil {
		t.Fatal(e)
	}
	if spec.Swagger != "2.0" || spec.BasePath != "/api/v1" {
		t.Fatal(spec.Swagger, spec.BasePath)
	}
	mux := Router(service.New(repo.NewMemory()))
	count := 0
	for path, methods := range spec.Paths {
		for verb, op := range methods {
			count++
			req := httptest.NewRequest(strings.ToUpper(verb), spec.BasePath+strings.ReplaceAll(path, "{id}", "8"), strings.NewReader(`{"title":"Test"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if _, ok := op.Responses[strconv.Itoa(w.Code)]; !ok || w.Code == 404 && !json.Valid(w.Body.Bytes()) {
				t.Fatal(verb, path, w.Code)
			}
		}
	}
	if count != 5 {
		t.Fatal(count)
	}
}
