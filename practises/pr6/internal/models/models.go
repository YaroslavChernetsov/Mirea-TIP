package models

import "time"

type User struct {
	ID    uint   `json:"id"`
	Name  string `gorm:"size:100;not null" json:"name"`
	Email string `gorm:"size:200;uniqueIndex;not null" json:"email"`
	Notes []Note `json:"-"`
}
type Note struct {
	ID        uint      `json:"id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Content   string    `json:"content"`
	UserID    uint      `gorm:"not null" json:"userId"`
	User      User      `json:"user"`
	Tags      []Tag     `gorm:"many2many:note_tags" json:"tags"`
	CreatedAt time.Time `json:"createdAt"`
}
type Tag struct {
	ID    uint   `json:"id"`
	Name  string `gorm:"size:50;uniqueIndex;not null" json:"name"`
	Notes []Note `gorm:"many2many:note_tags" json:"-"`
}
