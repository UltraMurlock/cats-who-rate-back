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

type CommentService struct {
	db          *sqlx.DB
	commentRepo *repository.CommentRepo
}

func NewCommentService(db *sqlx.DB, commentRepo *repository.CommentRepo) *CommentService {
	return &CommentService{db: db, commentRepo: commentRepo}
}

func (s *CommentService) ListByRestaurantID(
	ctx context.Context,
	restaurantID, page, limit int,
) ([]domain.Comment, int, error) {
	comments, total, err := s.commentRepo.ListByRestaurantID(ctx, s.db, restaurantID, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("comment service: list: %w", err)
	}

	return comments, total, nil
}

func (s *CommentService) Create(
	ctx context.Context,
	userID, restaurantID int,
	text string,
) (*domain.Comment, error) {
	comment, err := s.commentRepo.Create(ctx, s.db, userID, restaurantID, text)
	if err != nil {
		return nil, fmt.Errorf("comment service: create: %w", err)
	}

	return comment, nil
}

func (s *CommentService) Patch(
	ctx context.Context,
	commentID, userID, restaurantID int,
	text *string,
) (*domain.Comment, error) {
	if text != nil {
		trimmed := strings.TrimSpace(*text)
		if trimmed == "" {
			return nil, fmt.Errorf("comment service: patch: %w", common.ErrValidationError)
		}
	}

	if text == nil {
		return nil, fmt.Errorf("comment service: patch: %w", common.ErrValidationError)
	}

	exists, err := s.commentRepo.GetByID(ctx, s.db, commentID)
	if err != nil {
		return nil, fmt.Errorf("comment service: patch: %w", err)
	}

	if exists.UserID != userID {
		return nil, fmt.Errorf("comment service: patch: %w", common.ErrForbidden)
	}

	if exists.RestaurantID != restaurantID {
		return nil, fmt.Errorf("comment service: patch: %w", common.ErrValidationError)
	}

	comment, err := s.commentRepo.Patch(ctx, s.db, commentID, text)
	if err != nil {
		return nil, fmt.Errorf("comment service: patch: %w", err)
	}

	return comment, nil
}

func (s *CommentService) Delete(
	ctx context.Context,
	commentID, userID, restaurantID int,
) error {
	exists, err := s.commentRepo.GetByID(ctx, s.db, commentID)
	if err != nil {
		return fmt.Errorf("comment service: delete: %w", err)
	}

	if exists.UserID != userID {
		return fmt.Errorf("comment service: delete: %w", common.ErrForbidden)
	}

	if exists.RestaurantID != restaurantID {
		return fmt.Errorf("comment service: delete: %w", common.ErrValidationError)
	}

	if exists.DeletedAt != nil {
		return nil
	}

	if err := s.commentRepo.SoftDelete(ctx, s.db, commentID); err != nil {
		return fmt.Errorf("comment service: patch: %w", err)
	}

	return nil
}
