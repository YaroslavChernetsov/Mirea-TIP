package token

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/core"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
	Role  string `json:"role"`
	Kind  string `json:"kind"`
}
type Pair struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}
type Manager struct {
	key     []byte
	mu      sync.Mutex
	revoked map[string]time.Time
}

func New(key string) *Manager { return &Manager{key: []byte(key), revoked: map[string]time.Time{}} }
func (m *Manager) sign(u core.User, kind string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{RegisteredClaims: jwt.RegisteredClaims{ID: rand.Text(), Subject: u.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl))}, Email: u.Email, Role: u.Role, Kind: kind}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.key)
}
func (m *Manager) Issue(u core.User) (Pair, error) {
	a, e := m.sign(u, "access", 15*time.Minute)
	if e != nil {
		return Pair{}, e
	}
	r, e := m.sign(u, "refresh", 7*24*time.Hour)
	return Pair{a, r}, e
}

var ErrInvalid = errors.New("invalid token")

func (m *Manager) Parse(raw, kind string) (*Claims, error) {
	c := new(Claims)
	tok, e := jwt.ParseWithClaims(raw, c, func(*jwt.Token) (any, error) { return m.key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if e != nil || !tok.Valid || c.Kind != kind || c.ID == "" || c.Subject == "" {
		return nil, ErrInvalid
	}
	return c, nil
}
func (m *Manager) Rotate(raw string) (Pair, error) {
	c, e := m.Parse(raw, "refresh")
	if e != nil {
		return Pair{}, e
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for id, exp := range m.revoked {
		if !exp.After(now) {
			delete(m.revoked, id)
		}
	}
	if _, used := m.revoked[c.ID]; used || !c.ExpiresAt.After(now) {
		return Pair{}, ErrInvalid
	}
	p, e := m.Issue(core.User{ID: c.Subject, Email: c.Email, Role: c.Role})
	if e == nil {
		m.revoked[c.ID] = c.ExpiresAt.Time
	}
	return p, e
}
