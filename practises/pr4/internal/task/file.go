package task

import (
	"encoding/json"
	"errors"
	"os"
)

type snapshot struct {
	Next  int64
	Items map[int64]Task
}

func Open(path string) (*Store, error) {
	s := New()
	s.path = path
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var a snapshot
	if err = json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	if a.Items == nil {
		return nil, errors.New("missing items")
	}
	s.next = a.Next
	s.items = a.Items
	return s, nil
}
func (s *Store) save() error {
	if s.path == "" {
		return nil
	}
	b, e := json.Marshal(snapshot{s.next, s.items})
	if e != nil {
		return e
	}
	tmp := s.path + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, s.path)
}
