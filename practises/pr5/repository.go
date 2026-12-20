package main

import (
	"context"
	"database/sql"
	"time"
)

type Repo struct{ DB *sql.DB }
type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

func (r Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int
	err := r.DB.QueryRowContext(ctx, "INSERT INTO tasks(title) VALUES($1) RETURNING id", title).Scan(&id)
	return id, err
}
func (r Repo) CreateMany(ctx context.Context, titles []string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, title := range titles {
		if _, err = tx.ExecContext(ctx, "INSERT INTO tasks(title) VALUES($1)", title); err != nil {
			return err
		}
	}
	return tx.Commit()
}

const selectTasks = "SELECT id,title,done,created_at FROM tasks"

func (r Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	var t Task
	err := r.DB.QueryRowContext(ctx, selectTasks+" WHERE id=$1", id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
func (r Repo) ListTasks(ctx context.Context) ([]Task, error) {
	return r.list(ctx, selectTasks+" ORDER BY id")
}
func (r Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	return r.list(ctx, selectTasks+" WHERE done=$1 ORDER BY id", done)
}
func (r Repo) list(ctx context.Context, query string, args ...any) ([]Task, error) {
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
