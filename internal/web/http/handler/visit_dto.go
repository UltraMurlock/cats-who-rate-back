package handler

import (
	"time"
	"unnamed-app-back/internal/domain"
)

type visitResponse struct {
	ID           int        `json:"id"`
	RestaurantID int        `json:"restaurant_id"`
	Date         time.Time  `json:"date"`
	CreatedAt    time.Time  `json:"created_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

func toVisitResponse(v *domain.Visit) visitResponse {
	return visitResponse{
		ID:           v.ID,
		RestaurantID: v.RestaurantID,
		Date:         v.Date,
		CreatedAt:    v.CreatedAt,
		DeletedAt:    v.DeletedAt,
	}
}

type visitCollectionResponse struct {
	Visits []visitResponse `json:"visits"`
}

func toVisitCollectionResponse(v []domain.Visit) visitCollectionResponse {
	response := visitCollectionResponse{
		Visits: make([]visitResponse, len(v)),
	}

	for i := range v {
		response.Visits[i] = toVisitResponse(&v[i])
	}

	return response
}

type createVisitRequest struct {
	Date time.Time `json:"date" validate:"required"`
}
