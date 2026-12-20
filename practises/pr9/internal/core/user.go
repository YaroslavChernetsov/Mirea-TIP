package core

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Hash  string `json:"-"`
}
