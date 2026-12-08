package handler

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/service"
	"cats-who-rate-back/internal/web/http/httputils"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

type CategoryHandler struct {
	log             *slog.Logger
	categoryService *service.CategoryService
}

func NewCategoryHandler(
	log *slog.Logger,
	categoryService *service.CategoryService,
) *CategoryHandler {
	return &CategoryHandler{log: log, categoryService: categoryService}
}

// List returns a page of non-deleted categories.
// @Tags        Categories
// @Produce     json
// @Param       page query int false "Page number" default(1) minimum(1)
// @Param       limit query int false "Page size" default(20) minimum(1) maximum(100)
// @Success     200 {object} categoryCollectionResponse "Categories collection"
// @Security    BearerAuth
// @Router      /categories [get]
func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := httputils.ParsePaginationQuery(r)
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid pagination parameters")
		return
	}

	categories, total, err := h.categoryService.List(r.Context(), page, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCategoryCollectionResponse(categories, page, limit, total)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Create creates a new category.
// @Tags        Categories
// @Accept      json
// @Produce     json
// @Param       request body createCategoryRequest true "New category data"
// @Success     201 {object} categoryResponse "Created category"
// @Security    BearerAuth
// @Router      /categories [post]
func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request createCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	category, err := h.categoryService.Create(r.Context(), request.Name)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCategoryResponse(category)
	httputils.WriteJSON(w, http.StatusCreated, response)
}

// Patch updates a category by id.
// @Tags        Categories
// @Accept      json
// @Produce     json
// @Param       category_id path int true "Category ID"
// @Param       request body patchCategoryRequest true "Patch"
// @Success     200 {object} categoryResponse "Updated category"
// @Security    BearerAuth
// @Router      /categories/{category_id} [patch]
func (h *CategoryHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("category_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid category_id")
		return
	}

	var request patchCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	category, err := h.categoryService.Patch(r.Context(), id, request.Name)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCategoryResponse(category)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Delete soft-deletes a category by id.
// @Tags        Categories
// @Param       category_id path int true "Category ID"
// @Success     204 "Category deleted"
// @Security    BearerAuth
// @Router      /categories/{category_id} [delete]
func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("category_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid category_id")
		return
	}

	if err := h.categoryService.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CategoryHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, common.ErrNotFound):
		httputils.WriteError(w, http.StatusNotFound, "not_found", "")
	case errors.Is(err, common.ErrValidationError):
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "")
	case errors.Is(err, common.ErrConflict):
		httputils.WriteError(w, http.StatusConflict, "conflict", "")
	default:
		h.log.Error("category handler", "error", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal_error", "")
	}
}
