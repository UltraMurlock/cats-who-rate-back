package domain

import (
	"time"
)

type Visit struct {
	ID           int        `db:"id"`
	RestaurantID int        `db:"restaurant_id"`
	Date         time.Time  `db:"date"`
	CreatedAt    time.Time  `db:"created_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}
