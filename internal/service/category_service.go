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

type CategoryService struct {
	db           *sqlx.DB
	categoryRepo *repository.CategoryRepo
}

func NewCategoryService(db *sqlx.DB, categoryRepo *repository.CategoryRepo) *CategoryService {
	return &CategoryService{db: db, categoryRepo: categoryRepo}
}

func (s *CategoryService) List(
	ctx context.Context,
	page, limit int,
) ([]domain.Category, int, error) {
	categories, total, err := s.categoryRepo.ListActive(ctx, s.db, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("category service: list: %w", err)
	}

	return categories, total, nil
}

func (s *CategoryService) Create(
	ctx context.Context,
	name string,
) (*domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("category service: create: %w", common.ErrValidationError)
	}

	category, err := s.categoryRepo.Create(ctx, s.db, name)
	if err != nil {
		return nil, fmt.Errorf("category service: create: %w", err)
	}

	return category, nil
}

func (s *CategoryService) Patch(
	ctx context.Context,
	id int,
	name *string,
) (*domain.Category, error) {
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return nil, fmt.Errorf("category service: patch: %w", common.ErrValidationError)
		}

		name = &trimmed
	}

	if name == nil {
		return nil, fmt.Errorf("category service: patch: %w", common.ErrValidationError)
	}

	category, err := s.categoryRepo.Patch(ctx, s.db, id, name)
	if err != nil {
		return nil, fmt.Errorf("category service: patch: %w", err)
	}

	return category, nil
}

func (s *CategoryService) Delete(
	ctx context.Context,
	id int,
) error {
	exists, err := s.categoryRepo.GetByID(ctx, s.db, id)
	if err != nil {
		return fmt.Errorf("category service: delete: %w", err)
	}

	if exists.DeletedAt != nil {
		return nil
	}

	if err := s.categoryRepo.SoftDelete(ctx, s.db, id); err != nil {
		return fmt.Errorf("category service: delete: %w", err)
	}

	return nil
}
