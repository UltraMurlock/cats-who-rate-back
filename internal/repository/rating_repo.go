package repository

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository/database"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type RatingRepo struct{}

func NewRatingRepo() *RatingRepo {
	return &RatingRepo{}
}

func (r *RatingRepo) ListByRestaurantID(
	ctx context.Context,
	q database.Querier,
	restaurantID int,
) ([]domain.Rating, error) {
	const query = `
		SELECT DISTINCT ON (user_id) 
			id, user_id, restaurant_id, score, created_at, deleted_at
		FROM ratings
		WHERE restaurant_id = $1 AND deleted_at IS NULL
		ORDER BY user_id, created_at DESC
	`

	var ratings []domain.Rating
	err := q.SelectContext(ctx, &ratings, query, restaurantID)
	if err != nil {
		return nil, fmt.Errorf("rating repo: list by restaurant id: %w", err)
	}

	return ratings, nil
}

func (r *RatingRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.Rating, error) {
	const query = `
		SELECT id, user_id, restaurant_id, score, created_at, deleted_at
		FROM ratings
		WHERE id = $1
	`

	var rating domain.Rating
	err := q.GetContext(ctx, &rating, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("rating repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("rating repo: get by id: %w", err)
	}

	return &rating, nil
}

func (r *RatingRepo) Create(
	ctx context.Context,
	q database.Querier,
	userID, restaurantID int,
	score int16,
) (*domain.Rating, error) {
	const query = `
		INSERT INTO ratings (user_id, restaurant_id, score)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, restaurant_id, score, created_at, deleted_at
	`

	var rating domain.Rating
	err := q.GetContext(ctx, &rating, query, userID, restaurantID, score)
	if err != nil {
		return nil, fmt.Errorf("rating repo: create: %w", err)
	}

	return &rating, nil
}

func (r *RatingRepo) SoftDelete(
	ctx context.Context,
	q database.Querier,
	id int,
) error {
	const query = `
		UPDATE ratings
		SET deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id
	`

	var deletedID int
	err := q.GetContext(ctx, &deletedID, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("rating repo: soft delete: %w", common.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("rating repo: soft delete: %w", err)
	}

	return nil
}
