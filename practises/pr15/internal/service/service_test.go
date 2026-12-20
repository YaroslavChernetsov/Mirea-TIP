package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo map[string]User

func (r stubRepo) ByEmail(email string) (User, error) {
	u, ok := r[email]
	if !ok {
		return User{}, fmt.Errorf("%s: %w", email, ErrNotFound)
	}
	return u, nil
}
func TestService_FindIDByEmail(t *testing.T) {
	email := "dev@example.com"
	s := New(stubRepo{email: {42, email}})
	t.Run("found", func(t *testing.T) {
		id, e := s.FindIDByEmail(email)
		require.NoError(t, e)
		assert.Equal(t, int64(42), id)
	})
	t.Run("missing", func(t *testing.T) {
		id, e := s.FindIDByEmail("other@example.com")
		require.Error(t, e)
		assert.ErrorIs(t, e, ErrNotFound)
		assert.Zero(t, id)
	})
}
