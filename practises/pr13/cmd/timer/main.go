package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr13/internal/work"
)

// Серия вызовов позволяет измерить функцию быстрее разрешения системных часов.
func timed(name string, fn func(int) int, count int) {
	start := time.Now()
	var result int64
	for range count {
		result += int64(fn(38))
	}
	elapsed := time.Since(start)
	if result != 39088169*int64(count) {
		log.Fatal("unexpected sum")
	}
	fmt.Printf("%s n=38 repetitions=%d total=%v mean=%.2f ns\n", name, count, elapsed, float64(elapsed.Nanoseconds())/float64(count))
}
func main() { timed("Fib", work.Fib, 5); timed("FibFast", work.FibFast, 1000000) }
