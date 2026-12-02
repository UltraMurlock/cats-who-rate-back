package service

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/common/auth"
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/repository"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type LoginOutput struct {
	User      *domain.User
	Token     string
	ExpiresAt time.Time
}

type AuthService struct {
	db       *sqlx.DB
	userRepo *repository.UserRepo
	jwt      *auth.JWTManager
}

func NewAuthService(
	db *sqlx.DB,
	userRepo *repository.UserRepo,
	jwt *auth.JWTManager,
) *AuthService {
	return &AuthService{db: db, userRepo: userRepo, jwt: jwt}
}

func (s *AuthService) Login(
	ctx context.Context,
	login, password string,
) (*LoginOutput, error) {
	login = strings.TrimSpace(login)
	password = strings.TrimSpace(password)
	if login == "" || password == "" {
		return nil, fmt.Errorf("auth service: login: %w", common.ErrValidationError)
	}

	u, err := s.userRepo.GetByLogin(ctx, s.db, login)

	if errors.Is(err, common.ErrNotFound) {
		return nil, fmt.Errorf("auth service: login: %w", common.ErrInvalidCredentials)
	}

	if err != nil {
		return nil, fmt.Errorf("auth service: login: %w", err)
	}

	if err := auth.CheckPassword(u.PasswordHash, password); err != nil {
		return nil, fmt.Errorf("auth service: login: %w", common.ErrInvalidCredentials)
	}

	token, expiresAt, err := s.jwt.Generate(u.ID, u.Login)
	if err != nil {
		return nil, fmt.Errorf("auth service: login: %w", err)
	}

	return &LoginOutput{
		User:      u,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
