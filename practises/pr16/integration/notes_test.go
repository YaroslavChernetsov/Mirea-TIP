package integration

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/core"
	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/core/service"
	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/db"
	httpapi "github.com/Dilvi/Mirea-TIP/practises/pr16/internal/http"
	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/repo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

type suite struct {
	server *httptest.Server
	db     *sql.DB
}

func prepare(t *testing.T, dsn string) suite {
	t.Helper()
	if dsn == "" {
		t.Skip("set DB_DSN for isolated notes_test")
	}
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil {
		t.Fatal("invalid DSN")
	}
	require.Equal(t, "notes_test", cfg.Database)
	schema := pgx.Identifier{"test_" + strings.ToLower(rand.Text())}.Sanitize()
	admin := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { admin.Close() })
	_, e = admin.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, e)
	t.Cleanup(func() { _, e := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); require.NoError(t, e) })
	cfg.RuntimeParams["search_path"] = schema
	d := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { d.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	require.NoError(t, db.Migrate(ctx, d))
	require.NoError(t, db.Migrate(ctx, d))
	s := httptest.NewServer(httpapi.Router(service.New(repo.Postgres{DB: d})))
	t.Cleanup(s.Close)
	return suite{s, d}
}
func (s suite) call(t *testing.T, method, path, body string, want int, out any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r, e := http.NewRequestWithContext(ctx, method, s.server.URL+path, strings.NewReader(body))
	require.NoError(t, e)
	r.Header.Set("Content-Type", "application/json")
	res, e := s.server.Client().Do(r)
	require.NoError(t, e)
	defer res.Body.Close()
	b, e := io.ReadAll(res.Body)
	require.NoError(t, e)
	t.Logf("%s %s => %d", method, path, res.StatusCode)
	require.Equal(t, want, res.StatusCode, string(b))
	if want == 204 {
		require.Empty(t, b)
		return
	}
	require.Equal(t, "application/json", res.Header.Get("Content-Type"))
	require.True(t, json.Valid(b))
	if want == 201 {
		require.Equal(t, "/notes/1", res.Header.Get("Location"))
	}
	if want >= 400 {
		var problem map[string]string
		require.NoError(t, json.Unmarshal(b, &problem))
		require.NotEmpty(t, problem["error"])
	}
	if out != nil {
		require.NoError(t, json.Unmarshal(b, out))
	}
}
func (s suite) count(t *testing.T, want int) {
	var n int
	require.NoError(t, s.db.QueryRow("SELECT count(*) FROM notes").Scan(&n))
	t.Logf("SELECT count(*) FROM notes => %d", n)
	require.Equal(t, want, n)
}
func crud(t *testing.T, s suite) {
	s.count(t, 0)
	var created, got, edited core.Note
	s.call(t, "POST", "/notes", `{"title":"  Go  ","content":"old"}`, 201, &created)
	require.EqualValues(t, 1, created.ID)
	require.Equal(t, "Go", created.Title)
	require.False(t, created.CreatedAt.IsZero())
	s.count(t, 1)
	s.call(t, "GET", "/notes/1", "", 200, &got)
	require.Equal(t, created, got)
	s.call(t, "PATCH", "/notes/1", `{"content":"new"}`, 200, &edited)
	require.True(t, edited.UpdatedAt.After(created.UpdatedAt))
	require.Equal(t, created.Title, edited.Title)
	require.Equal(t, "new", edited.Content)
	var title, content string
	require.NoError(t, s.db.QueryRow("SELECT title,content FROM notes WHERE id=$1", 1).Scan(&title, &content))
	t.Log("SELECT title,content FROM notes WHERE id=1 =>", title, content)
	require.Equal(t, "Go", title)
	require.Equal(t, "new", content)
	s.call(t, "DELETE", "/notes/1", "", 204, nil)
	s.count(t, 0)
	s.call(t, "GET", "/notes/1", "", 404, nil)
}
func TestCRUD(t *testing.T) { t.Parallel(); crud(t, prepare(t, os.Getenv("DB_DSN"))) }
func TestPage(t *testing.T) {
	t.Parallel()
	s := prepare(t, os.Getenv("DB_DSN"))
	b, e := os.ReadFile("testdata/seed.sql")
	require.NoError(t, e)
	_, e = s.db.Exec(string(b))
	require.NoError(t, e)
	s.count(t, 4)
	var notes []core.Note
	for i, title := range []string{"Go server", "Go test", "Go benchmark", ""} {
		s.call(t, "GET", fmt.Sprintf("/notes?q=go&limit=1&page=%d", i+1), "", 200, &notes)
		if title == "" {
			require.Empty(t, notes)
		} else {
			require.Len(t, notes, 1)
			require.Equal(t, title, notes[0].Title)
		}
	}
}
func TestInvalid(t *testing.T) {
	t.Parallel()
	s := prepare(t, os.Getenv("DB_DSN"))
	for _, body := range []string{"{", "{}", `{"title":"  "}`, `{"title":"x","extra":1}`} {
		s.call(t, "POST", "/notes", body, 400, nil)
	}
	s.call(t, "GET", "/notes/bad", "", 400, nil)
	s.call(t, "GET", "/notes?limit=0", "", 400, nil)
	s.call(t, "GET", "/notes/999", "", 404, nil)
	s.call(t, "PATCH", "/notes/999", `{"title":"x"}`, 404, nil)
	s.call(t, "DELETE", "/notes/999", "", 404, nil)
	s.count(t, 0)
}
