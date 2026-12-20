package notes

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr8/internal/web"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func (r *Repo) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, q *http.Request) { web.JSON(w, 200, map[string]string{"status": "ok"}) })
	for _, path := range []string{"GET /api/v1/notes", "POST /api/v1/notes", "GET /api/v1/notes/{id}", "PATCH /api/v1/notes/{id}", "DELETE /api/v1/notes/{id}", "GET /api/v1/notes/stats"} {
		mux.HandleFunc(path, r.handle)
	}
	return mux
}
func (r *Repo) handle(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
	defer cancel()
	var id bson.ObjectID
	var err error
	raw := req.PathValue("id")
	if raw != "" {
		id, err = bson.ObjectIDFromHex(raw)
		if err != nil {
			web.Error(w, 400, "invalid ObjectID")
			return
		}
	}
	var result any
	status := 200
	switch req.Method {
	case "GET":
		if raw != "" {
			result, err = r.ByID(ctx, id)
			break
		}
		if strings.HasSuffix(req.URL.Path, "/stats") {
			result, err = r.Stats(ctx)
			break
		}
		q := req.URL.Query()
		limit, skip := int64(20), int64(0)
		for k, v := range map[string]*int64{"limit": &limit, "skip": &skip} {
			if q.Has(k) {
				num, e := strconv.ParseInt(q.Get(k), 10, 64)
				if e != nil || num < 0 || k == "limit" && (num == 0 || num > 200) {
					web.Error(w, 400, "invalid "+k)
					return
				}
				*v = num
			}
		}
		if q.Has("after") {
			if _, e := bson.ObjectIDFromHex(q.Get("after")); e != nil || skip != 0 {
				web.Error(w, 400, "invalid cursor")
				return
			}
		}
		result, err = r.List(ctx, q.Get("q"), q.Get("after"), limit, skip)
	case "DELETE":
		err = r.Delete(ctx, id)
		status = 204
	default:
		var in struct{ Title, Content *string }
		if !web.Decode(w, req, &in) {
			return
		}
		changes := bson.M{}
		var title, content string
		if in.Title != nil {
			title = strings.TrimSpace(*in.Title)
			changes["title"] = title
		}
		if in.Content != nil {
			content = *in.Content
			changes["content"] = content
		}
		if len(changes) == 0 || (req.Method == "POST" || in.Title != nil) && title == "" {
			web.Error(w, 400, "invalid note")
			return
		}
		if req.Method == "POST" {
			result, err = r.Create(ctx, title, content)
			status = 201
		} else {
			result, err = r.Update(ctx, id, changes)
		}
	}
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		web.Error(w, 404, "not found")
	case mongo.IsDuplicateKeyError(err):
		web.Error(w, 409, "duplicate title")
	case err != nil:
		web.Error(w, 503, "database unavailable")
	case status == 204:
		w.WriteHeader(204)
	default:
		web.JSON(w, status, result)
	}
}
