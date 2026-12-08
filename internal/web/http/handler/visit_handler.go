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

type VisitHandler struct {
	log          *slog.Logger
	visitService *service.VisitService
}

func NewVisitHandler(
	log *slog.Logger,
	visitService *service.VisitService,
) *VisitHandler {
	return &VisitHandler{log: log, visitService: visitService}
}

// ListByRestaurantID returns a page of non-deleted visits for a restaurant.
// @Tags        Visits
// @Produce     json
// @Param       page query int false "Page number" default(1) minimum(1)
// @Param       limit query int false "Page size" default(20) minimum(1) maximum(100)
// @Param       restaurant_id path int true "Restaurant ID"
// @Success     200 {object} visitCollectionResponse "Visits collection"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/visits [get]
func (h *VisitHandler) ListByRestaurantID(w http.ResponseWriter, r *http.Request) {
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

	visits, total, err := h.visitService.ListByRestaurantID(r.Context(), restaurantID, page, limit)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toVisitCollectionResponse(visits, page, limit, total)
	httputils.WriteJSON(w, http.StatusOK, response)
}

// Create creates a visit for a restaurant.
// @Tags        Visits
// @Accept      json
// @Produce     json
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       request body createVisitRequest true "New visit data"
// @Success     201 {object} visitResponse "Created visit"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/visits [post]
func (h *VisitHandler) Create(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	var request createVisitRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid json")
		return
	}

	visit, err := h.visitService.Create(r.Context(), restaurantID, request.Date)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	response := toVisitResponse(visit)
	httputils.WriteJSON(w, http.StatusCreated, response)
}

// Delete soft-deletes a visit by id.
// @Tags        Visits
// @Param       restaurant_id path int true "Restaurant ID"
// @Param       visit_id path int true "Visit ID"
// @Success     204 "Visit deleted"
// @Security    BearerAuth
// @Router      /restaurants/{restaurant_id}/visits/{visit_id} [delete]
func (h *VisitHandler) Delete(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.Atoi(r.PathValue("restaurant_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid restaurant_id")
		return
	}

	visitID, err := strconv.Atoi(r.PathValue("visit_id"))
	if err != nil {
		httputils.WriteError(w, http.StatusBadRequest, "validation_error", "invalid visit_id")
		return
	}

	err = h.visitService.Delete(r.Context(), visitID, restaurantID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *VisitHandler) writeServiceError(w http.ResponseWriter, err error) {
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
		h.log.Error("visit handler", "error", err)
		httputils.WriteError(w, http.StatusInternalServerError, "internal_error", "")
	}
}
