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

type RestaurantHandler struct {
	log               *slog.Logger
	restaurantService *service.RestaurantService
}

func NewRestaurantHandler(
	log *slog.Logger,
	restaurantService *service.RestaurantService,
) *RestaurantHandler {
	return &RestaurantHandler{log: log, restaurantService: restaurantService}
}

// List returns a page of non-deleted restaurants.
// @Tags        Restaurants
// @Produce     json
// @Param       page query int false "Page number" default(1) minimum(1)
// @Param       limit query int false "Page size" default(20) minimum(1) maximum(100)
// @Success     200 {object} restaurantCollectionResponse "Restaurants collection"
// @Security    BearerAuth
// @Router      /restaurants [get]
func (h *RestaurantHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := httputils.ParsePaginationQuery(r)
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid pagination parameters")
		return
	}

	restaurants, total, err := h.restaurantService.List(r.Context(), page, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toRestaurantCollectionResponse(restaurants, page, limit, total)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Create creates a new restaurant.
// @Tags        Restaurants
// @Accept      json
// @Produce     json
// @Param       request body createRestaurantRequest true "New restaurant data"
// @Success     201 {object} restaurantResponse "Created restaurant"
// @Security    BearerAuth
// @Router      /restaurants [post]
func (h *RestaurantHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request createRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	restaurant, err := h.restaurantService.Create(r.Context(), request.CategoryID, request.Name, request.Address)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toRestaurantResponse(restaurant)
	httputils.WriteJSON(w, http.StatusCreated, response)
}

// Patch updates a restaurant by id.
// @Tags        Restaurants
// @Accept      json
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       request body patchRestaurantRequest true "Patch"
// @Success     200 {object} restaurantResponse "Updated restaurant"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id} [patch]
func (h *RestaurantHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	var request patchRestaurantRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	restaurant, err := h.restaurantService.Patch(r.Context(), id, request.CategoryID, request.Name, request.Address)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toRestaurantResponse(restaurant)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Delete soft-deletes a restaurant by id.
// @Tags        Restaurants
// @Param       restaurant_id path int true "Restaurant ID"
// @Success     204 "Restaurant deleted"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id} [delete]
func (h *RestaurantHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	if err := h.restaurantService.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *RestaurantHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, common.ErrNotFound):
		httputils.WriteError(w, http.StatusNotFound, "not_found", "")
	case errors.Is(err, common.ErrValidationError):
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "")
	case errors.Is(err, common.ErrConflict):
		httputils.WriteError(w, http.StatusConflict, "conflict", "")
	default:
		h.log.Error("restaurant handler", "error", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal_error", "")
	}
}
