package domain

import (
	"time"
)

type Restaurant struct {
	ID         int        `db:"id"`
	CategoryID int        `db:"category_id"`
	Name       string     `db:"name"`
	Address    string     `db:"address"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at"`
}
