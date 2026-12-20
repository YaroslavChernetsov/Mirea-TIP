package repo

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core"
)

type Memory struct {
	mu    sync.RWMutex
	items map[int64]core.Note
	last  int64
}

func NewMemory() *Memory { return &Memory{items: map[int64]core.Note{}} }
func (m *Memory) Insert(ctx context.Context, in core.NoteCreate) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.last++
	now := time.Now().UTC()
	n := core.Note{ID: m.last, Title: in.Title, Content: in.Content, CreatedAt: now, UpdatedAt: now}
	m.items[n.ID] = n
	return n, nil
}
func (m *Memory) Get(ctx context.Context, id int64) (core.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.items[id]
	if !ok {
		return core.Note{}, core.ErrMissing
	}
	return v, nil
}
func (m *Memory) List(ctx context.Context, q string, offset, limit int) ([]core.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	notes := []core.Note{}
	for _, n := range m.items {
		if strings.Contains(strings.ToLower(n.Title), strings.ToLower(q)) {
			notes = append(notes, n)
		}
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].ID < notes[j].ID })
	return notes[min(offset, len(notes)):min(offset+limit, len(notes))], nil
}
func (m *Memory) Update(ctx context.Context, id int64, in core.NoteUpdate) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.items[id]
	if !ok {
		return v, core.ErrMissing
	}
	if in.Title != nil {
		v.Title = *in.Title
	}
	if in.Content != nil {
		v.Content = *in.Content
	}
	v.UpdatedAt = time.Now().UTC()
	m.items[id] = v
	return v, nil
}
func (m *Memory) Delete(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return core.ErrMissing
	}
	delete(m.items, id)
	return nil
}
