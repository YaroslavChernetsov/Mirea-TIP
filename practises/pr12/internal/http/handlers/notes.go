package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr12/internal/web"
)

type Handler struct{ Service *service.Service }
type Error struct {
	Error string `json:"error" example:"invalid note"`
}

func finish(w http.ResponseWriter, status int, v any, e error) {
	switch {
	case errors.Is(e, core.ErrMissing):
		web.Error(w, 404, e.Error())
	case errors.Is(e, core.ErrInvalid):
		web.Error(w, 400, e.Error())
	case e != nil:
		web.Error(w, 500, "storage error")
	case status == 204:
		w.WriteHeader(204)
	default:
		web.JSON(w, status, v)
	}
}
func parse(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if e != nil || id <= 0 {
		web.Error(w, 400, "invalid id")
		return 0, false
	}
	return id, true
}

// @Summary Список заметок
// @Tags notes
// @Produce json
// @Param q query string false "Фрагмент заголовка"
// @Param page query int false "Страница" minimum(1) maximum(1000000) default(1)
// @Param limit query int false "Размер страницы" minimum(1) maximum(100) default(20)
// @Success 200 {array} core.Note
// @Failure 400 {object} Error
// @Failure 500 {object} Error
// @Router /notes [get]
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit := 1, 20
	for k, p := range map[string]*int{"page": &page, "limit": &limit} {
		if q.Has(k) {
			v, e := strconv.Atoi(q.Get(k))
			if e != nil {
				web.Error(w, 400, "invalid "+k)
				return
			}
			*p = v
		}
	}
	notes, e := h.Service.List(r.Context(), q.Get("q"), page, limit)
	finish(w, 200, notes, e)
}

// @Summary Создать заметку
// @Tags notes
// @Produce json
// @Accept json
// @Param input body core.NoteCreate true "Заметка"
// @Success 201 {object} core.Note
// @Failure 400 {object} Error
// @Failure 415 {object} Error
// @Failure 500 {object} Error
// @Router /notes [post]
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in core.NoteCreate
	if !web.Decode(w, r, &in) {
		return
	}
	n, e := h.Service.Create(r.Context(), in)
	if e == nil {
		w.Header().Set("Location", fmt.Sprintf("%s/%d", r.URL.Path, n.ID))
	}
	finish(w, 201, n, e)
}

// @Summary Получить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Номер заметки" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} Error
// @Failure 404 {object} Error
// @Failure 500 {object} Error
// @Router /notes/{id} [get]
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parse(w, r)
	if !ok {
		return
	}
	n, e := h.Service.Get(r.Context(), id)
	finish(w, 200, n, e)
}

// @Summary Изменить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Номер заметки" minimum(1)
// @Accept json
// @Param input body core.NoteUpdate true "Заметка"
// @Success 200 {object} core.Note
// @Failure 400 {object} Error
// @Failure 404 {object} Error
// @Failure 415 {object} Error
// @Failure 500 {object} Error
// @Router /notes/{id} [patch]
func (h Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, ok := parse(w, r)
	if !ok {
		return
	}
	var in core.NoteUpdate
	if !web.Decode(w, r, &in) {
		return
	}
	n, e := h.Service.Update(r.Context(), id, in)
	finish(w, 200, n, e)
}

// @Summary Удалить заметку
// @Tags notes
// @Produce json
// @Param id path int true "Номер заметки" minimum(1)
// @Success 204 "No Content"
// @Failure 400 {object} Error
// @Failure 404 {object} Error
// @Failure 500 {object} Error
// @Router /notes/{id} [delete]
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parse(w, r)
	if !ok {
		return
	}
	finish(w, 204, nil, h.Service.Delete(r.Context(), id))
}
