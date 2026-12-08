package handler

import (
	"cats-who-rate-back/internal/common"
	"cats-who-rate-back/internal/service"
	"cats-who-rate-back/internal/web/http/httputils"
	"cats-who-rate-back/internal/web/http/middleware"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

type CommentHandler struct {
	log            *slog.Logger
	commentService *service.CommentService
}

func NewCommentHandler(
	log *slog.Logger,
	commentService *service.CommentService,
) *CommentHandler {
	return &CommentHandler{log: log, commentService: commentService}
}

// ListByRestaurantID returns a page of non-deleted comments for a restaurant.
// @Tags        Comments
// @Produce     json
// @Param       page query int false "Page number" default(1) minimum(1)
// @Param       limit query int false "Page size" default(20) minimum(1) maximum(100)
// @Param       restaurant_id path int true "Restaurant ID"
// @Success     200 {object} commentCollectionResponse "Comments collection"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/comments [get]
func (h *CommentHandler) ListByRestaurantID(w http.ResponseWriter, r *http.Request) {
	page, limit, err := httputils.ParsePaginationQuery(r)
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid pagination parameters")
		return
	}

	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	comments, total, err := h.commentService.ListByRestaurantID(r.Context(), restaurantID, page, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCommentCollectionResponse(comments, page, limit, total)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Create creates a comment for a restaurant.
// @Tags        Comments
// @Accept      json
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       request body createCommentRequest true "New comment data"
// @Success     201 {object} commentResponse "Created comment"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/comments [post]
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "")
		return
	}

	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	var request createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	comment, err := h.commentService.Create(r.Context(), userID, restaurantID, request.Text)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCommentResponse(comment)
	httputils.WriteJSON(w, http.StatusCreated, response)
}

// Patch updates a comment by id.
// @Tags        Comments
// @Accept      json
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       comment_id path int true "Comment ID"
// @Param       request body patchCommentRequest true "Patch"
// @Success     200 {object} commentResponse "Updated comment"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/comments/{comment_id} [patch]
func (h *CommentHandler) Patch(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "")
		return
	}

	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	commentID, err := strconv.Atoi(r.PathValue("comment_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid comment_id")
		return
	}

	var request patchCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	comment, err := h.commentService.Patch(r.Context(), commentID, userID, restaurantID, request.Text)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toCommentResponse(comment)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Delete soft-deletes a comment by id.
// @Tags        Comments
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       comment_id path int true "Comment ID"
// @Success     204 "Comment deleted"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/comments/{comment_id} [delete]
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputils.WriteError(w, http.StatusUnauthorized, "unauthorized", "")
		return
	}

	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	commentID, err := strconv.Atoi(r.PathValue("comment_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid comment_id")
		return
	}

	if err := h.commentService.Delete(r.Context(), commentID, userID, restaurantID); err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CommentHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, common.ErrNotFound):
		httputils.WriteError(w, http.StatusNotFound, "not_found", "")
	case errors.Is(err, common.ErrValidationError):
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "")
	case errors.Is(err, common.ErrForbidden):
		httputils.WriteError(w, http.StatusForbidden, "forbidden", "")
	case errors.Is(err, common.ErrConflict):
		httputils.WriteError(w, http.StatusConflict, "conflict", "")
	default:
		h.log.Error("comment handler", "error", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal_error", "")
	}
}
