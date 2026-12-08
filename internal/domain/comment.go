package domain

import "time"

type Comment struct {
	ID           int        `db:"id"`
	UserID       int        `db:"user_id"`
	RestaurantID int        `db:"restaurant_id"`
	Text         string     `db:"text"`
	IsEdited     bool       `db:"is_edited"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}
