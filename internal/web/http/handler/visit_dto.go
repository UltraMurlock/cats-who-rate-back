package handler

import (
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/web/http/httputils"
	"time"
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
	Visits     []visitResponse          `json:"visits"`
	Pagination httputils.PaginationMeta `json:"pagination"`
}

func toVisitCollectionResponse(visits []domain.Visit, page, limit, total int) visitCollectionResponse {
	response := visitCollectionResponse{
		Visits:     make([]visitResponse, len(visits)),
		Pagination: httputils.BuildPaginationMeta(page, limit, total),
	}

	for i := range visits {
		response.Visits[i] = toVisitResponse(&visits[i])
	}

	return response
}

type createVisitRequest struct {
	Date time.Time `json:"date" validate:"required"`
}
