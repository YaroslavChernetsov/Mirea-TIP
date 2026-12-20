package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

func TestNoDSN(t *testing.T) {
	if _, e := openDB(t.Context(), ""); e == nil {
		t.Fatal("empty DSN")
	}
}
func TestRollback(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	db, e := openDB(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	r := Repo{db}
	before, e := r.ListTasks(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.CreateMany(ctx, []string{"rollback", ""}); e == nil {
		t.Fatal("expected constraint error")
	}
	after, e := r.ListTasks(ctx)
	if e != nil || len(before) != len(after) {
		t.Fatal(e, len(after))
	}
	if _, e = r.FindByID(ctx, -1); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
}
