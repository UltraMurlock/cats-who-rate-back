package domain

import (
	"time"
)

type User struct {
	ID           int       `db:"id"`
	Login        string    `db:"login"`
	DisplayName  string    `db:"display_name"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}
