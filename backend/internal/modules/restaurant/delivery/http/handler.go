package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/datebite/backend/internal/modules/restaurant/application"
	"github.com/datebite/backend/internal/modules/restaurant/domain"
	"github.com/datebite/backend/internal/platform/httpx"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *application.Service
	authMW  func(http.Handler) http.Handler
}

func NewHandler(service *application.Service, authMW func(http.Handler) http.Handler) *Handler {
	return &Handler{service: service, authMW: authMW}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/restaurants", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Get("/", h.search)
		r.Get("/{restaurantID}", h.getDetail)
	})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}

	q := r.URL.Query()
	query := domain.SearchQuery{
		Food: q.Get("food"),
	}

	if b := q.Get("budget"); b != "" {
		parsed, err := strconv.Atoi(b)
		if err != nil {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter budget harus angka 1-4", nil)
			return
		}
		query.BudgetTier = &parsed
	}
	if latStr, lngStr := q.Get("lat"), q.Get("lng"); latStr != "" && lngStr != "" {
		lat, err1 := strconv.ParseFloat(latStr, 64)
		lng, err2 := strconv.ParseFloat(lngStr, 64)
		if err1 == nil && err2 == nil {
			query.Latitude = &lat
			query.Longitude = &lng
		}
	}
	if radStr := q.Get("radiusKm"); radStr != "" {
		if rad, err := strconv.ParseFloat(radStr, 64); err == nil && rad > 0 {
			query.RadiusKm = &rad
		}
	}

	res, err := h.service.Search(r.Context(), query)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) getDetail(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	rest, err := h.service.GetByID(r.Context(), chi.URLParam(r, "restaurantID"))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"restaurant": rest})
}

func (h *Handler) ensureService(w http.ResponseWriter) bool {
	if h.service == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database belum terhubung", nil)
		return false
	}
	return true
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sharederr.ErrValidation):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Parameter pencarian tidak valid", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "RESTAURANT_NOT_FOUND", "Restoran tidak ditemukan", nil)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan saat mencari restoran", nil)
	}
}
