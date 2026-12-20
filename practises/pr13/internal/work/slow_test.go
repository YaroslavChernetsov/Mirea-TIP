package work

import "testing"

func TestFibonacci(t *testing.T) {
	for n, want := range []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55} {
		if Fib(n) != want || FibFast(n) != want {
			t.Fatal(n)
		}
	}
	if Fib(30) != 832040 || FibFast(30) != 832040 {
		t.Fatal("Fib(30)")
	}
}
func BenchmarkFib(b *testing.B) {
	for b.Loop() {
		Fib(30)
	}
}
func BenchmarkFibFast(b *testing.B) {
	for b.Loop() {
		FibFast(30)
	}
}
