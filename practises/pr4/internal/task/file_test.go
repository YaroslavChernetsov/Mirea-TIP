package task

import (
	"path/filepath"
	"testing"
)

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "items.json")
	s, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Change(0, "work", nil, false); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	if task, ok := s.Get(1); !ok || task.Title != "work" {
		t.Fatal(task)
	}
}
