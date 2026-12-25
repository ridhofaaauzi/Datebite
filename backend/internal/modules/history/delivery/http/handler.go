package http

import (
	"errors"
	"net/http"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/history/application"
	"github.com/datebite/backend/internal/modules/history/domain"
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
	r.Route("/history", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Get("/", h.getOverview)
		r.Post("/", h.recordVisit)
	})
}

type recordVisitRequest struct {
	RestaurantID *string `json:"restaurantId"`
	FoodID       *string `json:"foodId"`
	SessionID    *string `json:"sessionId"`
	Notes        *string `json:"notes"`
}

func (h *Handler) getOverview(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	overview, err := h.service.GetOverview(r.Context(), middleware.GetUserID(r.Context()))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, overview)
}

func (h *Handler) recordVisit(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req recordVisitRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	visit, err := h.service.RecordVisit(r.Context(), domain.RecordVisitInput{
		UserID:       middleware.GetUserID(r.Context()),
		RestaurantID: req.RestaurantID,
		FoodID:       req.FoodID,
		SessionID:    req.SessionID,
		Notes:        req.Notes,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"visit": visit})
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
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Minimal pilih restoran atau makanan untuk dicatat ke riwayat", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ROOM_REQUIRED", "Hubungkan ruang makan bersama dulu untuk mencatat riwayat", nil)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
	}
}
