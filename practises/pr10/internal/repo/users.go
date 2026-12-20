package repo

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Dilvi/Mirea-TIP/practises/pr10/internal/core"
	"golang.org/x/crypto/bcrypt"
)

type Users struct {
	byID map[string]core.User
	hash map[string][]byte
}

func New(admin, user string) (*Users, error) {
	u := &Users{map[string]core.User{}, map[string][]byte{}}
	for i, role := range []string{"admin", "user"} {
		id := strconv.Itoa(i + 1)
		email := role + "@example.com"
		pw := []string{admin, user}[i]
		if len(pw) < 8 {
			return nil, errors.New("set ADMIN_PASSWORD and USER_PASSWORD (8+ bytes)")
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if e != nil {
			return nil, e
		}
		u.byID[id] = core.User{ID: id, Email: email, Role: role}
		u.hash[email] = hash
	}
	return u, nil
}
func (u *Users) Find(id string) (core.User, bool) { v, ok := u.byID[id]; return v, ok }
func (u *Users) Check(email, pw string) (core.User, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	if bcrypt.CompareHashAndPassword(u.hash[email], []byte(pw)) == nil {
		for _, v := range u.byID {
			if v.Email == email {
				return v, true
			}
		}
	}
	return core.User{}, false
}
