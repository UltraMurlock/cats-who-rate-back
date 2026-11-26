package domain

import (
	"time"
)

type Rating struct {
	ID           int        `db:"id"`
	UserID       int        `db:"user_id"`
	RestaurantID int        `db:"restaurant_id"`
	Score        int16      `db:"score"`
	CreatedAt    time.Time  `db:"created_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}
