package service

import (
	"context"
	"fmt"
	"unnamed-app-back/internal/common"
	"unnamed-app-back/internal/domain"
	"unnamed-app-back/internal/repository"

	"github.com/jmoiron/sqlx"
)

type RatingService struct {
	db         *sqlx.DB
	ratingRepo *repository.RatingRepo
}

func NewRatingService(db *sqlx.DB, ratingRepo *repository.RatingRepo) *RatingService {
	return &RatingService{db: db, ratingRepo: ratingRepo}
}

func (s *RatingService) ListByRestaurantID(
	ctx context.Context,
	restaurantID int,
) ([]domain.Rating, error) {
	ratings, err := s.ratingRepo.ListByRestaurantID(ctx, s.db, restaurantID)
	if err != nil {
		return nil, fmt.Errorf("rating service: list by restaurant id: %w", err)
	}

	return ratings, nil
}

func (s *RatingService) Create(
	ctx context.Context,
	userID, restaurantID int,
	score int16,
) (*domain.Rating, error) {
	if score < 1 || score > 10 {
		return nil, fmt.Errorf("rating service: create: %w", common.ErrValidationError)
	}

	rating, err := s.ratingRepo.Create(ctx, s.db, userID, restaurantID, score)
	if err != nil {
		return nil, fmt.Errorf("rating service: create: %w", err)
	}

	return rating, nil
}

func (s *RatingService) Delete(
	ctx context.Context,
	ratingID, restaurantID, userID int,
) error {
	exists, err := s.ratingRepo.GetByID(ctx, s.db, ratingID)
	if err != nil {
		return fmt.Errorf("rating service: delete: %w", err)
	}

	if exists.UserID != userID {
		return fmt.Errorf("rating service: delete: %w", common.ErrForbidden)
	}

	if exists.RestaurantID != restaurantID {
		return fmt.Errorf("rating service: delete: %w", common.ErrValidationError)
	}

	if exists.DeletedAt != nil {
		return fmt.Errorf("rating service: delete: %w", common.ErrConflict)
	}

	if err := s.ratingRepo.SoftDelete(ctx, s.db, ratingID); err != nil {
		return fmt.Errorf("rating service: delete: %w", err)
	}

	return nil
}
