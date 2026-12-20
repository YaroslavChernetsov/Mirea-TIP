package core

import (
	"errors"
	"time"
)

type Note struct {
	ID        int64     `json:"id" example:"1"`
	Title     string    `json:"title" example:"План"`
	Content   string    `json:"content" example:"Запустить тесты"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type NoteCreate struct {
	Title   string `json:"title" binding:"required" minLength:"1" maxLength:"200" example:"План"`
	Content string `json:"content" example:"Запустить тесты"`
}
type NoteUpdate struct {
	Title   *string `json:"title,omitempty" example:"Итоги"`
	Content *string `json:"content,omitempty" example:"Тесты завершены"`
}

var ErrInvalid = errors.New("invalid note")
var ErrMissing = errors.New("note not found")
