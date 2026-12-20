package notes

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var Schema string

//go:embed index.sql
var Index string

const Search = "SELECT id,title FROM notes WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple','redis')"
const Offset = "SELECT id FROM notes ORDER BY created_at DESC,id DESC OFFSET $1 LIMIT 20"
const Keyset = "SELECT id FROM notes WHERE (created_at,id)<($1,$2) ORDER BY created_at DESC,id DESC LIMIT 20"
const byID = "SELECT id,title,content,created_at FROM notes WHERE id=$1"
const batch = "SELECT id,title,content,created_at FROM notes WHERE id=ANY($1) ORDER BY created_at DESC,id DESC"

type Note struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
	Created time.Time `json:"createdAt"`
}
type Store struct {
	DB   *sql.DB
	stmt *sql.Stmt
}

func Open(ctx context.Context, dsn string) (*Store, error) {
	if dsn == "" {
		return nil, errors.New("set DATABASE_URL")
	}
	d, e := sql.Open("pgx", dsn)
	if e != nil {
		return nil, e
	}
	d.SetConnMaxLifetime(30 * time.Minute)
	d.SetConnMaxIdleTime(5 * time.Minute)
	s := &Store{DB: d}
	s.Pool(2)
	if e = d.PingContext(ctx); e != nil {
		d.Close()
		return nil, e
	}
	return s, nil
}
func (s *Store) Pool(size int) { s.DB.SetMaxOpenConns(size); s.DB.SetMaxIdleConns(size) }
func (s *Store) Prepare(ctx context.Context) error {
	st, e := s.DB.PrepareContext(ctx, byID)
	if e == nil {
		s.stmt = st
	}
	return e
}
func (s *Store) Apply(ctx context.Context, ddl string) error {
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, ddl); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) Get(ctx context.Context, id int64) (Note, error) {
	var row *sql.Row
	if s.stmt == nil {
		row = s.DB.QueryRowContext(ctx, byID, id)
	} else {
		row = s.stmt.QueryRowContext(ctx, id)
	}
	var n Note
	e := row.Scan(&n.ID, &n.Title, &n.Content, &n.Created)
	return n, e
}
func (s *Store) ids(ctx context.Context, query string, args ...any) ([]int64, error) {
	rows, e := s.DB.QueryContext(ctx, query, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	ids := make([]int64, 0, 20)
	for rows.Next() {
		var id int64
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (s *Store) List(ctx context.Context, offset int, ts time.Time, id int64) ([]Note, error) {
	var ids []int64
	var e error
	if id == 0 {
		ids, e = s.ids(ctx, Offset, offset)
	} else {
		ids, e = s.ids(ctx, Keyset, ts, id)
	}
	if e != nil {
		return nil, e
	}
	out := make([]Note, 0, len(ids))
	if id == 0 {
		for _, key := range ids {
			n, e := s.Get(ctx, key)
			if e != nil {
				return nil, e
			}
			out = append(out, n)
		}
		return out, nil
	}
	rows, e := s.DB.QueryContext(ctx, batch, ids)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var n Note
		if e = rows.Scan(&n.ID, &n.Title, &n.Content, &n.Created); e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
