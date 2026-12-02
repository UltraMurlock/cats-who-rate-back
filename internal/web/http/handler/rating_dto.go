package handler

import (
	"cats-who-rate-back/internal/domain"
	"time"
)

type ratingResponse struct {
	ID           int        `json:"id"`
	UserID       int        `json:"user_id"`
	RestaurantID int        `json:"restaurant_id"`
	Score        int16      `json:"score"`
	CreatedAt    time.Time  `json:"created_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

func toRatingResponse(r *domain.Rating) ratingResponse {
	return ratingResponse{
		ID:           r.ID,
		UserID:       r.UserID,
		RestaurantID: r.RestaurantID,
		Score:        r.Score,
		CreatedAt:    r.CreatedAt,
		DeletedAt:    r.DeletedAt,
	}
}

type ratingCollectionResponse struct {
	Ratings []ratingResponse `json:"ratings"`
}

func toRatingCollectionResponse(ratings []domain.Rating) ratingCollectionResponse {
	response := ratingCollectionResponse{
		Ratings: make([]ratingResponse, len(ratings)),
	}

	for i := range ratings {
		response.Ratings[i] = toRatingResponse(&ratings[i])
	}

	return response
}

type createRatingRequest struct {
	Score int16 `json:"score" validate:"required"`
}
