package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	mode := flag.String("mode", "slow", "slow or fast")
	dur := flag.Duration("duration", 10*time.Second, "duration")
	flag.Parse()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 16}, Timeout: 10 * time.Second}
	var wg sync.WaitGroup
	var count, fail atomic.Int64
	until := time.Now().Add(*dur)
	for range 8 {
		wg.Go(func() {
			for time.Now().Before(until) {
				resp, e := client.Get("http://127.0.0.1:" + port + "/work?mode=" + *mode)
				if e != nil {
					fail.Add(1)
					continue
				}
				b, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				if e != nil || resp.StatusCode != 200 || !bytes.HasPrefix(b, []byte("fib(38)=39088169 ")) {
					fail.Add(1)
				} else {
					count.Add(1)
				}
			}
		})
	}
	wg.Wait()
	fmt.Printf("mode=%s clients=8 duration=%v completed=%d failed=%d\n", *mode, *dur, count.Load(), fail.Load())
	if fail.Load() != 0 {
		os.Exit(1)
	}
}
