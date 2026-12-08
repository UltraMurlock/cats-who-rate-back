package repository

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository/database"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type RestaurantRepo struct{}

func NewRestaurantRepo() *RestaurantRepo {
	return &RestaurantRepo{}
}

func (r *RestaurantRepo) ListActive(
	ctx context.Context,
	q database.Querier,
	page, limit int,
) ([]domain.Restaurant, int, error) {
	const query = `
		SELECT id, category_id, name, address, created_at, updated_at, deleted_at
		FROM restaurants
		WHERE deleted_at IS NULL
		LIMIT $1 OFFSET $2
	`

	var restaurants []domain.Restaurant
	err := q.SelectContext(ctx, &restaurants, query, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("restaurant repo: list active: %w", err)
	}

	const totalQuery = `
		SELECT COUNT(*)
		FROM restaurants
		WHERE deleted_at IS NULL
	`

	var total int
	err = q.GetContext(ctx, &total, totalQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("restaurant repo: list active: %w", err)
	}

	return restaurants, total, nil
}

func (r *RestaurantRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.Restaurant, error) {
	const query = `
		SELECT id, category_id, name, address, created_at, updated_at, deleted_at
		FROM restaurants
		WHERE id = $1
	`

	var restaurant domain.Restaurant
	err := q.GetContext(ctx, &restaurant, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("restaurant repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("restaurant repo: get by id: %w", err)
	}

	return &restaurant, nil
}

func (r *RestaurantRepo) Create(
	ctx context.Context,
	q database.Querier,
	categoryID int,
	name, address string,
) (*domain.Restaurant, error) {
	const query = `
		INSERT INTO restaurants (category_id, name, address)
		VALUES ($1, $2, $3)
		RETURNING id, category_id, name, address, created_at, updated_at, deleted_at
	`

	var restaurant domain.Restaurant
	err := q.GetContext(ctx, &restaurant, query, categoryID, name, address)
	if err != nil {
		return nil, fmt.Errorf("restaurant repo: create: %w", err)
	}

	return &restaurant, nil
}

func (r *RestaurantRepo) Patch(
	ctx context.Context,
	q database.Querier,
	id int,
	categoryID *int,
	name, address *string,
) (*domain.Restaurant, error) {
	sets := []string{"updated_at = now()"}
	args := []any{id}

	if categoryID != nil {
		args = append(args, *categoryID)
		sets = append(sets, fmt.Sprintf("category_id = $%d", len(args)))
	}

	if name != nil {
		args = append(args, *name)
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)))
	}

	if address != nil {
		args = append(args, *address)
		sets = append(sets, fmt.Sprintf("address = $%d", len(args)))
	}

	query := fmt.Sprintf(`
		UPDATE restaurants
		SET %s
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, category_id, name, address, created_at, updated_at, deleted_at
	`, strings.Join(sets, ", "))

	var restaurant domain.Restaurant
	err := q.GetContext(ctx, &restaurant, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("restaurant repo: patch: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("restaurant repo: patch: %w", err)
	}

	return &restaurant, nil
}

func (r *RestaurantRepo) SoftDelete(
	ctx context.Context,
	q database.Querier,
	id int,
) error {
	const query = `
		UPDATE restaurants
		SET updated_at = now(),
			deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id
	`

	var deletedID int
	err := q.GetContext(ctx, &deletedID, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("restaurant repo: soft delete: %w", common.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("restaurant repo: soft delete: %w", err)
	}

	return nil
}
