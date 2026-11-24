package handler

import (
	"time"
	"unnamed-app-back/internal/domain"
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
	Categories []categoryResponse `json:"categories"`
}

type createCategoryRequest struct {
	Name string `json:"name" validate:"required"`
}

type patchCategoryRequest struct {
	Name *string `json:"name"`
}
