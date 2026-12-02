package service

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository"
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
)

type VisitService struct {
	db        *sqlx.DB
	visitRepo *repository.VisitRepo
}

func NewVisitService(db *sqlx.DB, visitRepo *repository.VisitRepo) *VisitService {
	return &VisitService{db: db, visitRepo: visitRepo}
}

func (s *VisitService) ListByRestaurantID(
	ctx context.Context,
	restaurantID, page, limit int,
) ([]domain.Visit, int, error) {
	visits, total, err := s.visitRepo.ListByRestaurantID(ctx, s.db, restaurantID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("visit service: list by restaurant id: %w", err)
	}

	return visits, total, nil
}

func (s *VisitService) Create(
	ctx context.Context,
	restaurantID int,
	date time.Time,
) (*domain.Visit, error) {
	visit, err := s.visitRepo.Create(ctx, s.db, restaurantID, date)
	if err != nil {
		return nil, fmt.Errorf("visit service: create: %w", err)
	}

	return visit, nil
}

func (s *VisitService) Delete(
	ctx context.Context,
	visitID, restaurantID int,
) error {
	exists, err := s.visitRepo.GetByID(ctx, s.db, visitID)
	if err != nil {
		return fmt.Errorf("visit service: delete: %w", err)
	}

	if exists.RestaurantID != restaurantID {
		return fmt.Errorf("visit service: delete: %w", common.ErrValidationError)
	}

	if exists.DeletedAt != nil {
		return nil
	}

	if err := s.visitRepo.SoftDelete(ctx, s.db, visitID); err != nil {
		return fmt.Errorf("visit service: delete: %w", err)
	}

	return nil
}
