package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	for _, c := range []struct {
		name               string
		a, b, sum, product int
	}{{"positive", 3, 7, 10, 21}, {"zero", 0, 0, 0, 0}, {"negative", -3, -2, -5, 6}, {"mixed", 8, -8, 0, -64}} {
		t.Run(c.name, func(t *testing.T) {
			if got := Sum(c.a, c.b); got != c.sum {
				t.Fatalf("sum = %d, want %d", got, c.sum)
			}
			assert.Equal(t, c.product, Multiply(c.a, c.b))
		})
	}
}
func TestDivide(t *testing.T) {
	for _, c := range []struct {
		name       string
		a, b, want int
	}{{"exact", 10, 2, 5}, {"round", -7, 2, -3}, {"zero", 0, -2, 0}} {
		t.Run(c.name, func(t *testing.T) {
			got, e := Divide(c.a, c.b)
			require.NoError(t, e)
			assert.Equal(t, c.want, got)
			assert.Equal(t, got, MustDivide(c.a, c.b))
		})
	}
	_, e := Divide(2, 0)
	require.Error(t, e)
	assert.ErrorIs(t, e, ErrZero)
	require.PanicsWithValue(t, ErrZero, func() { MustDivide(2, 0) })
}
func FuzzSum(f *testing.F) {
	f.Add(0, -1)
	f.Add(5, 9)
	f.Fuzz(func(t *testing.T, a, b int) {
		if Sum(a, b) != Sum(b, a) || Sum(a, b)-b != a {
			t.Fatal(a, b)
		}
	})
}
func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		Sum(123, 456)
	}
}
