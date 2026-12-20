package task

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrMissing = errors.New("task not found")

type Store struct {
	path  string
	mu    sync.RWMutex
	items map[int64]Task
	next  int64
}

func New() *Store { return &Store{items: make(map[int64]Task)} }
func (s *Store) Get(id int64) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.items[id]
	return t, ok
}
func (s *Store) List(q string, done *bool) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Task{}
	q = strings.ToLower(q)
	for _, v := range s.items {
		if strings.Contains(strings.ToLower(v.Title), q) && (done == nil || v.Done == *done) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s *Store) Change(id int64, title string, done *bool, remove bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	old, had := s.items[id]
	t := old
	if id == 0 {
		s.next++
		t = Task{ID: s.next, CreatedAt: now}
	} else if !had {
		return Task{}, ErrMissing
	}
	if title != "" {
		t.Title = title
	}
	if done != nil {
		t.Done = *done
	}
	t.UpdatedAt = now
	if remove {
		delete(s.items, id)
	} else {
		s.items[t.ID] = t
	}
	if err := s.save(); err != nil {
		if had {
			s.items[id] = old
		} else {
			delete(s.items, t.ID)
			s.next--
		}
		return Task{}, err
	}
	return t, nil
}
