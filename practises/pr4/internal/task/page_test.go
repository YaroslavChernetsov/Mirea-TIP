package task

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestPageAndFilter(t *testing.T) {
	s := New()
	for i := range 5 {
		done := i%2 == 0
		if _, err := s.Change(0, "Task", &done, false); err != nil {
			t.Fatal(err)
		}
	}
	h := s.Router()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/tasks?done=true&page=2&limit=2", nil))
	var list []Task
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list) != 1 || list[0].ID != 5 {
		t.Fatal(w.Code, w.Body)
	}
}
