package handler

import (
	"cats-who-rate-back/internal/domain"
	"cats-who-rate-back/internal/web/http/httputils"
	"time"
)

type categoryResponse struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func toCategoryResponse(c *domain.Category) categoryResponse {
	return categoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		DeletedAt: c.DeletedAt,
	}
}

type categoryCollectionResponse struct {
	Categories []categoryResponse       `json:"categories"`
	Pagination httputils.PaginationMeta `json:"pagination"`
}

func toCategoryCollectionResponse(categories []domain.Category, page, limit, total int) categoryCollectionResponse {
	response := categoryCollectionResponse{
		Categories: make([]categoryResponse, len(categories)),
		Pagination: httputils.BuildPaginationMeta(page, limit, total),
	}

	for i := range categories {
		response.Categories[i] = toCategoryResponse(&categories[i])
	}

	return response
}

type createCategoryRequest struct {
	Name string `json:"name" validate:"required"`
}

type patchCategoryRequest struct {
	Name *string `json:"name"`
}
