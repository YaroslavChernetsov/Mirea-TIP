package db

import (
	"context"
	"database/sql"
	_ "embed"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrate.sql
var migration string

func Migrate(ctx context.Context, d *sql.DB) error {
	tx, e := d.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, migration); e != nil {
		return e
	}
	return tx.Commit()
}
