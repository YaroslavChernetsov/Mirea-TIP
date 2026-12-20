package httpapi

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/Dilvi/Mirea-TIP/practises/pr6/internal/models"
	"github.com/Dilvi/Mirea-TIP/practises/pr6/internal/web"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Router(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { web.JSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, Email string }
		if !web.Decode(w, r, &in) {
			return
		}
		u := models.User{Name: strings.TrimSpace(in.Name), Email: strings.ToLower(strings.TrimSpace(in.Email))}
		addr, e := mail.ParseAddress(u.Email)
		if u.Name == "" || e != nil || addr.Address != u.Email || len([]rune(u.Name)) > 100 || len(u.Email) > 200 {
			web.Error(w, 400, "invalid user")
			return
		}
		if e = db.WithContext(r.Context()).Create(&u).Error; e != nil {
			fail(w, e)
			return
		}
		web.JSON(w, 201, u)
	})
	mux.HandleFunc("POST /notes", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title, Content string
			UserID         uint
			Tags           []string
		}
		if !web.Decode(w, r, &in) {
			return
		}
		n := models.Note{Title: strings.TrimSpace(in.Title), Content: in.Content, UserID: in.UserID}
		if n.Title == "" || len([]rune(n.Title)) > 200 || n.UserID == 0 {
			web.Error(w, 400, "invalid note")
			return
		}
		names := map[string]bool{}
		for _, name := range in.Tags {
			name = strings.TrimSpace(name)
			if name == "" || len([]rune(name)) > 50 {
				web.Error(w, 400, "invalid tag")
				return
			}
			names[name] = true
		}
		err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&n.User, n.UserID).Error; err != nil {
				return err
			}
			for name := range names {
				tag := models.Tag{Name: name}
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&tag).Error; err != nil {
					return err
				}
				if err := tx.Where("name = ?", name).First(&tag).Error; err != nil {
					return err
				}
				n.Tags = append(n.Tags, tag)
			}
			return tx.Omit("User", "Tags.*").Create(&n).Error
		})
		if err != nil {
			fail(w, err)
			return
		}
		web.JSON(w, 201, n)
	})
	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseUint(r.PathValue("id"), 10, 63)
		if e != nil || id == 0 {
			web.Error(w, 400, "invalid id")
			return
		}
		var n models.Note
		if e = db.WithContext(r.Context()).Preload("User").Preload("Tags").First(&n, id).Error; e != nil {
			fail(w, e)
			return
		}
		web.JSON(w, 200, n)
	})
	return mux
}
func fail(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, gorm.ErrDuplicatedKey):
		web.Error(w, 409, "duplicate")
	case errors.Is(e, gorm.ErrRecordNotFound):
		web.Error(w, 404, "not found")
	default:
		web.Error(w, 500, "database error")
	}
}
