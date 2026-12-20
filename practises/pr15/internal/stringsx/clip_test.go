package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	for _, c := range []struct {
		name, s string
		max     int
		want    string
	}{{"empty", "", 2, ""}, {"zero", "go", 0, ""}, {"negative", "go", -1, ""}, {"equal", "go", 2, "go"}, {"longer", "abc", 5, "abc"}, {"shorter", "abc", 2, "ab"}, {"unicode", "ёжик", 2, "ёж"}} {
		t.Run(c.name, func(t *testing.T) { assert.Equal(t, c.want, Clip(c.s, c.max)) })
	}
}
