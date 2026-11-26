package service

import (
	"context"
	"fmt"
	"time"
	"unnamed-app-back/internal/common"
	"unnamed-app-back/internal/domain"
	"unnamed-app-back/internal/repository"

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
	restaurantID int,
) ([]domain.Visit, error) {
	visits, err := s.visitRepo.ListByRestaurantID(ctx, s.db, restaurantID)
	if err != nil {
		return nil, fmt.Errorf("visit service: list by restaurant id: %w", err)
	}

	return visits, nil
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
		return fmt.Errorf("visit service: delete: %w", common.ErrConflict)
	}

	if err := s.visitRepo.SoftDelete(ctx, s.db, visitID); err != nil {
		return fmt.Errorf("visit service: delete: %w", err)
	}

	return nil
}
