package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"unnamed-app-back/internal/common"
	"unnamed-app-back/internal/service"
	"unnamed-app-back/internal/web/http/httputils"
	"unnamed-app-back/internal/web/http/middleware"
)

type RatingHandler struct {
	log           *slog.Logger
	ratingService *service.RatingService
}

func NewRatingHandler(
	log *slog.Logger,
	ratingService *service.RatingService,
) *RatingHandler {
	return &RatingHandler{log: log, ratingService: ratingService}
}

// ListByRestaurantID returns last by user non-deleted ratings for a restaurant.
// @Tags        Ratings
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Success     200 {object} ratingCollectionResponse "Ratings collection"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/ratings [get]
func (h *RatingHandler) ListByRestaurantID(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	ratings, err := h.ratingService.ListByRestaurantID(r.Context(), restaurantID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := ratingCollectionResponse{
		Ratings: make([]ratingResponse, len(ratings)),
	}

	for i := range ratings {
		response.Ratings[i] = toRatingResponse(&ratings[i])
	}

	httputils.WriteJSON(w, http.StatusOK, response)
}

// Create creates a rating for a restaurant.
// @Tags        Ratings
// @Accept      json
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       request body createRatingRequest true "New rating data"
// @Success     201 {object} ratingResponse "Created rating"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/ratings [post]
func (h *RatingHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var request createRatingRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	rating, err := h.ratingService.Create(r.Context(), userID, restaurantID, request.Score)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toRatingResponse(rating)
	httputils.WriteJSON(w, http.StatusCreated, response)
}

// Delete soft-deletes a rating by id.
// @Tags        Ratings
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       rating_id path int true "Rating ID"
// @Success     204 "Rating deleted"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/ratings/{rating_id} [delete]
func (h *RatingHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	ratingID, err := strconv.Atoi(r.PathValue("rating_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid rating_id")
		return
	}

	err = h.ratingService.Delete(r.Context(), ratingID, restaurantID, userID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *RatingHandler) writeServiceError(w http.ResponseWriter, err error) {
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
		h.log.Error("list handler", "error", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal_error", "")
	}
}
