package token

import (
	"crypto/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/core"
	"github.com/golang-jwt/jwt/v5"
)

func TestToken(t *testing.T) {
	m := New(rand.Text() + rand.Text())
	u := core.User{ID: "2", Role: "user"}
	p, e := m.Issue(u)
	if e != nil {
		t.Fatal(e)
	}
	for raw, kind := range map[string]string{p.Access: "access", p.Refresh: "refresh"} {
		c, e := m.Parse(raw, kind)
		if e != nil {
			t.Fatal(e)
		}
		if c.ExpiresAt.Sub(c.IssuedAt.Time) != map[string]time.Duration{"access": 15 * time.Minute, "refresh": 168 * time.Hour}[kind] {
			t.Fatal(kind)
		}
	}
	c, e := m.Parse(p.Access, "access")
	if e != nil {
		t.Fatal(e)
	}
	invalid, e := jwt.NewWithClaims(jwt.SigningMethodHS512, c).SignedString(m.key)
	if e != nil {
		t.Fatal(e)
	}
	expired, e := m.sign(u, "access", -time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	for name, raw := range map[string]string{"expired": expired, "algorithm": invalid, "wrong_type": p.Refresh, "broken": "invalid"} {
		t.Run(name, func(t *testing.T) {
			if _, e := m.Parse(raw, "access"); e == nil {
				t.Fatal("accepted")
			}
		})
	}
	t.Run("concurrent_rotation", func(t *testing.T) {
		var wg sync.WaitGroup
		var ok atomic.Int32
		for range 20 {
			wg.Go(func() {
				if _, e := m.Rotate(p.Refresh); e == nil {
					ok.Add(1)
				}
			})
		}
		wg.Wait()
		if ok.Load() != 1 {
			t.Fatal(ok.Load())
		}
	})
}
