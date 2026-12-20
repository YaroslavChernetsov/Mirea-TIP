package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := openDB(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Println("Connected to PostgreSQL")
	repo := Repo{db}
	id, err := repo.CreateTask(ctx, "Review SQL")
	if err != nil {
		return err
	}
	fmt.Println("Inserted task id =", id)
	if err = repo.CreateMany(ctx, []string{"Run tests", "Check plan"}); err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "UPDATE tasks SET done=true WHERE id=$1", id); err != nil {
		return err
	}
	t, err := repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	fmt.Println("FindByID:", *t)
	all, err := repo.ListTasks(ctx)
	if err != nil {
		return err
	}
	for _, a := range all {
		fmt.Printf("#%d %-15s done=%t %s\n", a.ID, a.Title, a.Done, a.CreatedAt.Format(time.RFC3339))
	}
	done, err := repo.ListDone(ctx, true)
	if err != nil {
		return err
	}
	fmt.Println("ListDone(true):", len(done))
	for _, size := range []int{1, 4, 8} {
		db.SetMaxOpenConns(size)
		db.SetMaxIdleConns(size)
		if err = measure(ctx, repo, id); err != nil {
			return err
		}
	}
	return nil
}
func measure(ctx context.Context, r Repo, id int) error {
	start := time.Now()
	stats := r.DB.Stats()
	results := make(chan error, 8)
	for range 8 {
		go func() {
			for range 100 {
				if _, err := r.FindByID(ctx, id); err != nil {
					results <- err
					return
				}
			}
			results <- nil
		}()
	}
	for range 8 {
		if err := <-results; err != nil {
			return err
		}
	}
	end := r.DB.Stats()
	fmt.Printf("max=%d idle=%d reads=800 elapsed=%v waits=%d\n", end.MaxOpenConnections, end.Idle, time.Since(start), end.WaitCount-stats.WaitCount)
	return nil
}
