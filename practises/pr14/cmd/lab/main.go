package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr14/internal/notes"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func plan(ctx context.Context, db *sql.DB, q string, args ...any) {
	fmt.Println(q, args)
	rows, e := db.QueryContext(ctx, "EXPLAIN (ANALYZE, BUFFERS) "+q, args...)
	check(e)
	defer rows.Close()
	for rows.Next() {
		var line string
		check(rows.Scan(&line))
		fmt.Println(line)
	}
	check(rows.Err())
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	s, e := notes.Open(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal("database unavailable")
	}
	defer s.DB.Close()
	// Только новая таблица. Если notes уже существует, транзакция прервётся.
	check(s.Apply(ctx, notes.Schema))
	var count int
	check(s.DB.QueryRowContext(ctx, "SELECT count(*) FROM notes").Scan(&count))
	fmt.Printf("rows=%d clients=12 warmup=24 requests=360 page=20 offset=30000\n", count)
	cursor, e := s.Get(ctx, 20001)
	check(e)
	after := "/notes?after=20001&time=" + url.QueryEscape(cursor.Created.UTC().Format(time.RFC3339Nano))
	before, e := s.List(ctx, 30000, time.Time{}, 0)
	check(e)
	srv := httptest.NewServer(s.Router())
	defer srv.Close()
	for _, phase := range []string{"before", "after"} {
		page := "/notes?offset=30000"
		if phase == "after" {
			check(s.Apply(ctx, notes.Index))
			check(s.Prepare(ctx))
			next, e := s.List(ctx, 0, cursor.Created, cursor.ID)
			check(e)
			if !reflect.DeepEqual(before, next) || len(next) != 20 {
				log.Fatal("different pages")
			}
			fmt.Println("Same page:", next[0].ID, next[19].ID, "queries 21 -> 2")
			page = after
		}
		fmt.Println("Plans", phase)
		plan(ctx, s.DB, notes.Search)
		plan(ctx, s.DB, notes.Offset, 30000)
		if phase == "after" {
			plan(ctx, s.DB, notes.Keyset, cursor.Created, cursor.ID)
		}
		for _, maxOpen := range []int{2, 8, 16} {
			s.Pool(maxOpen)
			for _, path := range []string{page, "/notes/19000"} {
				load(s.DB, srv.URL, path, phase, maxOpen)
			}
		}
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT calls,round(total_exec_time::numeric,2),round(mean_exec_time::numeric,4),left(query,70) FROM pg_stat_statements WHERE dbid=(SELECT oid FROM pg_database WHERE datname=current_database()) ORDER BY total_exec_time DESC LIMIT 10`)
	check(e)
	defer rows.Close()
	fmt.Println("calls total_ms mean_ms SQL")
	for rows.Next() {
		var calls int
		var total, mean float64
		var q string
		check(rows.Scan(&calls, &total, &mean, &q))
		fmt.Println(calls, total, mean, strings.Join(strings.Fields(q), " "))
	}
	check(rows.Err())
}
