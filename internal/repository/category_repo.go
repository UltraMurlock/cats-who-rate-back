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

	"github.com/jackc/pgx/v5/pgconn"
)

type CategoryRepo struct{}

func NewCategoryRepo() *CategoryRepo {
	return &CategoryRepo{}
}

func (r *CategoryRepo) ListActive(
	ctx context.Context,
	q database.Querier,
	page, limit int,
) ([]domain.Category, int, error) {
	const query = `
		SELECT id, name, created_at, updated_at, deleted_at
		FROM categories
		WHERE deleted_at IS NULL
		LIMIT $1 OFFSET $2
	`

	var categories []domain.Category
	err := q.SelectContext(ctx, &categories, query, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, fmt.Errorf("category repo: list active: %w", err)
	}

	const totalQuery = `
		SELECT COUNT(*)
		FROM categories
		WHERE deleted_at IS NULL
	`

	var total int
	err = q.GetContext(ctx, &total, totalQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("category repo: list active: %w", err)
	}

	return categories, total, nil
}

func (r *CategoryRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.Category, error) {
	const query = `
		SELECT id, name, created_at, updated_at, deleted_at
		FROM categories
		WHERE id = $1
	`

	var category domain.Category
	err := q.GetContext(ctx, &category, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("category repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("category repo: get by id: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepo) Create(
	ctx context.Context,
	q database.Querier,
	name string,
) (*domain.Category, error) {
	const query = `
		INSERT INTO categories (name)
		VALUES ($1)
		RETURNING id, name, created_at, updated_at, deleted_at
	`

	var category domain.Category
	err := q.GetContext(ctx, &category, query, name)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, fmt.Errorf("category repo: patch: %w", common.ErrConflict)
	}
	if err != nil {
		return nil, fmt.Errorf("category repo: create: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepo) Patch(
	ctx context.Context,
	q database.Querier,
	id int,
	name *string,
) (*domain.Category, error) {
	sets := []string{"updated_at = now()"}
	args := []any{id}

	if name != nil {
		args = append(args, *name)
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)))
	}

	query := fmt.Sprintf(`
		UPDATE categories
		SET %s
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, created_at, updated_at, deleted_at
	`, strings.Join(sets, ", "))

	var category domain.Category
	err := q.GetContext(ctx, &category, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("category repo: patch: %w", common.ErrNotFound)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, fmt.Errorf("category repo: patch: %w", common.ErrConflict)
	}
	if err != nil {
		return nil, fmt.Errorf("category repo: patch: %w", err)
	}

	return &category, nil
}

func (r *CategoryRepo) SoftDelete(
	ctx context.Context,
	q database.Querier,
	id int,
) error {
	const query = `
		UPDATE categories
		SET updated_at = now(),
			deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id
	`

	var deletedID int
	err := q.GetContext(ctx, &deletedID, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("category repo: soft delete: %w", common.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("category repo: soft delete: %w", err)
	}

	return nil
}
