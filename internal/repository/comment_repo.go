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

type CommentRepo struct{}

func NewCommentRepo() *CommentRepo {
	return &CommentRepo{}
}

func (r *CommentRepo) ListByRestaurantID(
	ctx context.Context,
	q database.Querier,
	restaurantID, page, limit int,
) ([]domain.Comment, int, error) {
	const query = `
		SELECT id, user_id, restaurant_id, text, is_edited, created_at, updated_at, deleted_at
		FROM comments
		WHERE restaurant_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var comments []domain.Comment
	err := q.SelectContext(ctx, &comments, query, restaurantID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("comment repo: list by restaurant id: %w", err)
	}

	const totalQuery = `
		SELECT COUNT(*)
		FROM comments
		WHERE restaurant_id = $1 AND deleted_at IS NULL
	`

	var total int
	err = q.GetContext(ctx, &total, totalQuery, restaurantID)
	if err != nil {
		return nil, 0, fmt.Errorf("comment repo: list by restaurant id: %w", err)
	}

	return comments, total, nil
}

func (r *CommentRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.Comment, error) {
	const query = `
		SELECT id, user_id, restaurant_id, text, is_edited, created_at, updated_at, deleted_at
		FROM comments
		WHERE id = $1
	`

	var comment domain.Comment
	err := q.GetContext(ctx, &comment, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("comment repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("comment repo: get by id: %w", err)
	}

	return &comment, nil
}

func (r *CommentRepo) Create(
	ctx context.Context,
	q database.Querier,
	userID, restaurantID int,
	text string,
) (*domain.Comment, error) {
	const query = `
		INSERT INTO comments (user_id, restaurant_id, text)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, restaurant_id, text, is_edited, created_at, updated_at, deleted_at
	`

	var comment domain.Comment
	err := q.GetContext(ctx, &comment, query, userID, restaurantID, text)
	if err != nil {
		return nil, fmt.Errorf("comment repo: create: %w", err)
	}

	return &comment, nil
}

func (r *CommentRepo) Patch(
	ctx context.Context,
	q database.Querier,
	id int,
	text *string,
) (*domain.Comment, error) {
	sets := []string{"updated_at = now()", "is_edited = true"}
	args := []any{id}

	if text != nil {
		args = append(args, *text)
		sets = append(sets, fmt.Sprintf("text = $%d", len(args)))
	}

	query := fmt.Sprintf(`
		UPDATE comments
		SET %s
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, user_id, restaurant_id, text, is_edited, created_at, updated_at, deleted_at
	`, strings.Join(sets, ", "))

	var comment domain.Comment
	err := q.GetContext(ctx, &comment, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("comment repo: patch: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("comment repo: patch: %w", err)
	}

	return &comment, nil
}

func (r *CommentRepo) SoftDelete(
	ctx context.Context,
	q database.Querier,
	id int,
) error {
	const query = `
		UPDATE comments
		SET updated_at = now(),
			deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id
	`

	var deletedID int
	err := q.GetContext(ctx, &deletedID, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("comment repo: soft delete: %w", common.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("comment repo: soft delete: %w", err)
	}

	return nil
}
