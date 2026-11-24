package handler

import (
	"time"
	"unnamed-app-back/internal/domain"
)

type restaurantResponse struct {
	ID         int        `json:"id"`
	CategoryID int        `json:"category_id"`
	Name       string     `json:"name"`
	Address    string     `json:"address"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
}

func toRestaurantResponse(r *domain.Restaurant) restaurantResponse {
	return restaurantResponse{
		ID:         r.ID,
		CategoryID: r.CategoryID,
		Name:       r.Name,
		Address:    r.Address,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
		DeletedAt:  r.DeletedAt,
	}
}

type restaurantCollectionResponse struct {
	Restaurants []restaurantResponse `json:"restaurants"`
}

type createRestaurantRequest struct {
	CategoryID int    `json:"category_id" validate:"required"`
	Name       string `json:"name" validate:"required"`
	Address    string `json:"address" validate:"required"`
}

type patchRestaurantRequest struct {
	CategoryID *int    `json:"category_id"`
	Name       *string `json:"name"`
	Address    *string `json:"address"`
}
