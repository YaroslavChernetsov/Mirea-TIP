package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/core"
	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/repo"
	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/web"
	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
	Users *repo.Users
	Cost  int
}
type input struct{ Email, Password string }

func read(w http.ResponseWriter, r *http.Request) (input, bool) {
	var v input
	if !web.Decode(w, r, &v) {
		return v, false
	}
	v.Email = strings.ToLower(strings.TrimSpace(v.Email))
	addr, e := mail.ParseAddress(v.Email)
	if e != nil || addr.Address != v.Email || len(v.Email) > 254 || v.Password == "" || len(v.Password) > 72 {
		web.Error(w, 400, "invalid input")
		return v, false
	}
	return v, true
}
func success(w http.ResponseWriter, status int, u core.User) {
	web.JSON(w, status, map[string]any{"status": "ok", "user": u})
}
func (h Auth) Register(w http.ResponseWriter, r *http.Request) {
	in, ok := read(w, r)
	if !ok {
		return
	}
	if len([]rune(in.Password)) < 8 {
		web.Error(w, 400, "password too short")
		return
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(in.Password), h.Cost)
	if e != nil {
		web.Error(w, 500, "hash error")
		return
	}
	u, e := h.Users.Create(r.Context(), in.Email, hash)
	if errors.Is(e, sql.ErrNoRows) {
		web.Error(w, 409, "email_taken")
		return
	}
	if e != nil {
		web.Error(w, 500, "database error")
		return
	}
	success(w, 201, u)
}
func (h Auth) Login(w http.ResponseWriter, r *http.Request) {
	in, ok := read(w, r)
	if !ok {
		return
	}
	u, e := h.Users.ByEmail(r.Context(), in.Email)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		web.Error(w, 500, "database error")
		return
	}
	if e != nil || bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(in.Password)) != nil {
		web.Error(w, 401, "invalid_credentials")
		return
	}
	success(w, 200, u)
}
