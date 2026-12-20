package middleware

import (
	"context"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/platform/token"
	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/web"
)

type claimsKey struct{}

func Claims(r *http.Request) *token.Claims {
	c, _ := r.Context().Value(claimsKey{}).(*token.Claims)
	return c
}
func AuthN(m *token.Manager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			web.Error(w, 401, "missing bearer")
			return
		}
		c, e := m.Parse(fields[1], "access")
		if e != nil {
			web.Error(w, 401, "invalid token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
	})
}
func AuthZ(next http.HandlerFunc, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := Claims(r)
		if c == nil || !slices.Contains(roles, c.Role) {
			web.Error(w, 403, "forbidden")
			return
		}
		next(w, r)
	})
}

type Window struct {
	start    time.Time
	attempts int
}

func Limit(next http.HandlerFunc) http.HandlerFunc {
	var mu sync.Mutex
	clients := map[string]Window{}
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, e := net.SplitHostPort(r.RemoteAddr)
		if e != nil {
			ip = r.RemoteAddr
		}
		mu.Lock()
		for k, v := range clients {
			if time.Since(v.start) >= 5*time.Minute {
				delete(clients, k)
			}
		}
		v := clients[ip]
		if v.attempts == 0 {
			v.start = time.Now()
		}
		v.attempts++
		clients[ip] = v
		mu.Unlock()
		if v.attempts > 5 {
			web.Error(w, 429, "too many attempts")
			return
		}
		next(w, r)
	}
}
