package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core"
)

type Repository interface {
	Insert(context.Context, core.NoteCreate) (core.Note, error)
	Get(context.Context, int64) (core.Note, error)
	List(context.Context, string, int, int) ([]core.Note, error)
	Update(context.Context, int64, core.NoteUpdate) (core.Note, error)
	Delete(context.Context, int64) error
}
type Service struct{ store Repository }

func New(store Repository) *Service { return &Service{store} }
func valid(s string) bool           { return s != "" && utf8.RuneCountInString(s) <= 200 }
func (s *Service) Create(ctx context.Context, in core.NoteCreate) (core.Note, error) {
	in.Title = strings.TrimSpace(in.Title)
	if !valid(in.Title) {
		return core.Note{}, core.ErrInvalid
	}
	return s.store.Insert(ctx, in)
}
func (s *Service) Get(ctx context.Context, id int64) (core.Note, error) { return s.store.Get(ctx, id) }
func (s *Service) Delete(ctx context.Context, id int64) error           { return s.store.Delete(ctx, id) }
func (s *Service) List(ctx context.Context, q string, page, limit int) ([]core.Note, error) {
	if page < 1 || page > 1000000 || limit < 1 || limit > 100 {
		return nil, core.ErrInvalid
	}
	return s.store.List(ctx, strings.TrimSpace(q), (page-1)*limit, limit)
}
func (s *Service) Update(ctx context.Context, id int64, in core.NoteUpdate) (core.Note, error) {
	if in.Title == nil && in.Content == nil {
		return core.Note{}, core.ErrInvalid
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if !valid(title) {
			return core.Note{}, core.ErrInvalid
		}
		in.Title = &title
	}
	return s.store.Update(ctx, id, in)
}
