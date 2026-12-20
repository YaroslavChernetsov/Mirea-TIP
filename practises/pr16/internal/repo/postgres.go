package repo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Dilvi/Mirea-TIP/practises/pr16/internal/core"
)

type Postgres struct{ DB *sql.DB }

const columns = "id,title,content,created_at,updated_at"

func scan(row interface{ Scan(...any) error }) (core.Note, error) {
	var n core.Note
	e := row.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(e, sql.ErrNoRows) {
		e = core.ErrMissing
	}
	return n, e
}
func (p Postgres) Insert(ctx context.Context, in core.NoteCreate) (core.Note, error) {
	return scan(p.DB.QueryRowContext(ctx, "INSERT INTO notes(title,content) VALUES($1,$2) RETURNING "+columns, in.Title, in.Content))
}
func (p Postgres) Get(ctx context.Context, id int64) (core.Note, error) {
	return scan(p.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM notes WHERE id=$1", id))
}
func (p Postgres) Update(ctx context.Context, id int64, in core.NoteUpdate) (core.Note, error) {
	return scan(p.DB.QueryRowContext(ctx, "UPDATE notes SET title=coalesce($2,title),content=coalesce($3,content) WHERE id=$1 RETURNING "+columns, id, in.Title, in.Content))
}
func (p Postgres) Delete(ctx context.Context, id int64) error {
	res, e := p.DB.ExecContext(ctx, "DELETE FROM notes WHERE id=$1", id)
	if e != nil {
		return e
	}
	count, e := res.RowsAffected()
	if e == nil && count == 0 {
		return core.ErrMissing
	}
	return e
}
func (p Postgres) List(ctx context.Context, q string, offset, limit int) ([]core.Note, error) {
	rows, e := p.DB.QueryContext(ctx, "SELECT "+columns+" FROM notes WHERE strpos(lower(title),lower($1))>0 ORDER BY id OFFSET $2 LIMIT $3", q, offset, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	items := []core.Note{}
	for rows.Next() {
		n, e := scan(rows)
		if e != nil {
			return nil, e
		}
		items = append(items, n)
	}
	return items, rows.Err()
}
