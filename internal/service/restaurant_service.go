package service

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository"
	"context"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type RestaurantService struct {
	db             *sqlx.DB
	restaurantRepo *repository.RestaurantRepo
}

func NewRestaurantService(db *sqlx.DB, restaurantRepo *repository.RestaurantRepo) *RestaurantService {
	return &RestaurantService{db: db, restaurantRepo: restaurantRepo}
}

func (s *RestaurantService) List(
	ctx context.Context,
	page, limit int,
) ([]domain.Restaurant, int, error) {
	restaurants, total, err := s.restaurantRepo.ListActive(ctx, s.db, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("restaurant service: list: %w", err)
	}

	return restaurants, total, nil
}

func (s *RestaurantService) Create(
	ctx context.Context,
	categoryID int,
	name, address string,
) (*domain.Restaurant, error) {
	name = strings.TrimSpace(name)
	address = strings.TrimSpace(address)
	if name == "" || address == "" {
		return nil, fmt.Errorf("restaurant service: create: %w", common.ErrValidationError)
	}

	restaurant, err := s.restaurantRepo.Create(ctx, s.db, categoryID, name, address)
	if err != nil {
		return nil, fmt.Errorf("restaurant service: create: %w", err)
	}

	return restaurant, nil
}

func (s *RestaurantService) Patch(
	ctx context.Context,
	id int,
	categoryID *int,
	name, address *string,
) (*domain.Restaurant, error) {
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return nil, fmt.Errorf("restaurant service: patch: %w", common.ErrValidationError)
		}

		name = &trimmed
	}

	if address != nil {
		trimmed := strings.TrimSpace(*address)
		if trimmed == "" {
			return nil, fmt.Errorf("restaurant service: patch: %w", common.ErrValidationError)
		}

		address = &trimmed
	}

	if categoryID == nil && name == nil && address == nil {
		return nil, fmt.Errorf("restaurant service: patch: %w", common.ErrValidationError)
	}

	restaurant, err := s.restaurantRepo.Patch(ctx, s.db, id, categoryID, name, address)
	if err != nil {
		return nil, fmt.Errorf("restaurant service: patch: %w", err)
	}

	return restaurant, nil
}

func (s *RestaurantService) Delete(
	ctx context.Context,
	id int,
) error {
	exists, err := s.restaurantRepo.GetByID(ctx, s.db, id)
	if err != nil {
		return fmt.Errorf("restaurant service: delete: %w", err)
	}

	if exists.DeletedAt != nil {
		return nil
	}

	if err := s.restaurantRepo.SoftDelete(ctx, s.db, id); err != nil {
		return fmt.Errorf("restaurant service: delete: %w", err)
	}

	return nil
}
