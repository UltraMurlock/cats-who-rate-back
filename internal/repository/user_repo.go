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

type UserRepo struct{}

func NewUserRepo() *UserRepo {
	return &UserRepo{}
}

func (r *UserRepo) GetByID(
	ctx context.Context,
	q database.Querier,
	id int,
) (*domain.User, error) {
	const query = `
		SELECT id, login, display_name, password_hash, created_at
		FROM users
		WHERE id = $1
	`

	var u domain.User
	err := q.GetContext(ctx, &u, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("user repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("user repo: get by id: %w", err)
	}

	return &u, nil
}

func (r *UserRepo) GetByLogin(
	ctx context.Context,
	q database.Querier,
	login string,
) (*domain.User, error) {
	const query = `
		SELECT id, login, display_name, password_hash, created_at
		FROM users
		WHERE login = $1
	`

	var u domain.User
	err := q.GetContext(ctx, &u, query, login)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("user repo: get by id: %w", common.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("user repo: get by id: %w", err)
	}

	return &u, nil
}
