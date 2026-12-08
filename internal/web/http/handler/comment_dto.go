package handler

import (
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/web/http/httputils"
	"time"
)

type commentResponse struct {
	ID           int        `json:"id"`
	UserID       int        `json:"user_id"`
	RestaurantID int        `json:"restaurant_id"`
	Text         string     `json:"text"`
	IsEdited     bool       `json:"is_edited"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`
}

func toCommentResponse(c *domain.Comment) commentResponse {
	return commentResponse{
		ID:           c.ID,
		UserID:       c.UserID,
		RestaurantID: c.RestaurantID,
		Text:         c.Text,
		IsEdited:     c.IsEdited,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
		DeletedAt:    c.DeletedAt,
	}
}

type commentCollectionResponse struct {
	Comments   []commentResponse        `json:"comments"`
	Pagination httputils.PaginationMeta `json:"pagination"`
}

func toCommentCollectionResponse(comments []domain.Comment, page, limit, total int) commentCollectionResponse {
	response := commentCollectionResponse{
		Comments:   make([]commentResponse, len(comments)),
		Pagination: httputils.BuildPaginationMeta(page, limit, total),
	}

	for i := range comments {
		response.Comments[i] = toCommentResponse(&comments[i])
	}

	return response
}

type createCommentRequest struct {
	Text string `json:"text"`
}

type patchCommentRequest struct {
	Text *string `json:"text"`
}
