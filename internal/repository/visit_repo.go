package repository

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository/database"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type VisitRepo struct{}

func NewVisitRepo() *VisitRepo {
	return &VisitRepo{}
}

func (r *VisitRepo) ListByRestaurantID(
	ctx context.Context,
	q database.Querier,
	restaurantID, page, limit int,
) ([]domain.Visit, int, error) {
	const query = `
		SELECT id, restaurant_id, date, created_at, deleted_at
		FROM visits
		WHERE restaurant_id = $1 AND deleted_at IS NULL
		ORDER BY date DESC
		LIMIT $2 OFFSET $3
	`

	var visits []domain.Visit
	err := q.SelectContext(ctx, &visits, query, restaurantID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("visit repo: list by restaurant id: %w", err)
	}

	const totalQuery = `
		SELECT COUNT(*)
		FROM visits
		WHERE restaurant_id = $1 AND deleted_at IS NULL
	`

	var total int
	err = q.GetContext(ctx, &total, totalQuery, restaurantID)
	if err != nil {
		return nil, 0, fmt.Errorf("visit repo: list by restaurant id: %w", err)
	}

	return visits, total, nil
}

func (r *VisitRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.Visit, error) {
	const query = `
		SELECT id, restaurant_id, date, created_at, deleted_at
		FROM visits
		WHERE id = $1
	`

	var visit domain.Visit
	err := q.GetContext(ctx, &visit, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("visit repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("visit repo: get by id: %w", err)
	}

	return &visit, nil
}

func (r *VisitRepo) Create(
	ctx context.Context,
	q database.Querier,
	restaurantID int,
	date time.Time,
) (*domain.Visit, error) {
	const query = `
		INSERT INTO visits (restaurant_id, date)
		VALUES ($1, $2)
		RETURNING id, restaurant_id, date, created_at, deleted_at
	`

	var visit domain.Visit
	err := q.GetContext(ctx, &visit, query, restaurantID, date)
	if err != nil {
		return nil, fmt.Errorf("visit repo: create: %w", err)
	}

	return &visit, nil
}

func (r *VisitRepo) SoftDelete(
	ctx context.Context,
	q database.Querier,
	id int,
) error {
	const query = `
		UPDATE visits
		SET deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id
	`

	var deletedID int
	err := q.GetContext(ctx, &deletedID, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("visit repo: soft delete: %w", common.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("visit repo: soft delete: %w", err)
	}

	return nil
}
