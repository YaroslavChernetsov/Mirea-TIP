package repo

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"

	"github.com/Dilvi/Mirea-TIP/practises/pr9/internal/core"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schema string

type Users struct{ DB *sql.DB }

func Open(ctx context.Context, dsn string) (*Users, error) {
	if dsn == "" {
		return nil, errors.New("set DB_DSN")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		return nil, e
	}
	if _, e = db.ExecContext(ctx, schema); e != nil {
		db.Close()
		return nil, e
	}
	return &Users{db}, nil
}
func (u *Users) Create(ctx context.Context, email string, hash []byte) (core.User, error) {
	v := core.User{Email: email}
	e := u.DB.QueryRowContext(ctx, "INSERT INTO users(email,password_hash) VALUES ($1,$2) ON CONFLICT(email) DO NOTHING RETURNING id", email, string(hash)).Scan(&v.ID)
	return v, e
}
func (u *Users) ByEmail(ctx context.Context, email string) (core.User, error) {
	v := core.User{Email: email}
	e := u.DB.QueryRowContext(ctx, "SELECT id,password_hash FROM users WHERE email=$1", email).Scan(&v.ID, &v.Hash)
	return v, e
}
