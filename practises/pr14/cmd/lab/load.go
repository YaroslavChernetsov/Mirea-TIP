package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

func load(d *sql.DB, base, path, phase string, size int) {
	tr := &http.Transport{MaxIdleConnsPerHost: 12}
	defer tr.CloseIdleConnections()
	c := &http.Client{Timeout: 12 * time.Second}
	run := func() bool {
		resp, e := c.Get(base + path)
		if e != nil {
			return false
		}
		defer resp.Body.Close()
		_, e = io.Copy(io.Discard, resp.Body)
		return e == nil && resp.StatusCode == 200
	}
	for range 24 {
		if !run() {
			log.Fatal("warm-up failed")
		}
	}
	var samples [360]float64
	var fail atomic.Int64
	startStats := d.Stats()
	start := time.Now()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			for j := range 30 {
				t := time.Now()
				if !run() {
					fail.Add(1)
				}
				samples[i*30+j] = float64(time.Since(t)) / 1e6
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	end := d.Stats()
	sort.Float64s(samples[:])
	route := "list"
	if path == "/notes/19000" {
		route = "id"
	}
	fmt.Printf("%s %s max=%d RPS=%.1f p95=%.3f p99=%.3f err=%d(%.2f%%) open=%d idle=%d wait=%d wait_ms=%d\n", phase, route, size, 360/elapsed.Seconds(), samples[341], samples[356], fail.Load(), float64(fail.Load())*100/360, end.OpenConnections, end.Idle, end.WaitCount-startStats.WaitCount, (end.WaitDuration - startStats.WaitDuration).Milliseconds())
}
