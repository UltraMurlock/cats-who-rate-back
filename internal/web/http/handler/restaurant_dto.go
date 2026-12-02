package handler

import (
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/web/http/httputils"
	"time"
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
	Restaurants []restaurantResponse     `json:"restaurants"`
	Pagination  httputils.PaginationMeta `json:"pagination"`
}

func toRestaurantCollectionResponse(restaurants []domain.Restaurant, page, limit, total int) restaurantCollectionResponse {
	response := restaurantCollectionResponse{
		Restaurants: make([]restaurantResponse, len(restaurants)),
		Pagination:  httputils.BuildPaginationMeta(page, limit, total),
	}

	for i := range restaurants {
		response.Restaurants[i] = toRestaurantResponse(&restaurants[i])
	}

	return response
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
