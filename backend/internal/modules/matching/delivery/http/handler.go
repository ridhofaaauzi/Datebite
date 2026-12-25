package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/matching/application"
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
	r.Route("/matching", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Post("/sessions", h.startMatching)
		r.Get("/sessions/{sessionID}", h.getSession)
		r.Post("/sessions/{sessionID}/select", h.selectFood)
		r.Post("/terserah", h.runTerserah)
	})
}

type startMatchingRequest struct {
	BudgetTier *int    `json:"budgetTier"`
	CategoryID *string `json:"categoryId"`
}

type selectFoodRequest struct {
	FoodID string `json:"foodId"`
}

type terserahRequest struct {
	BudgetTier     *int     `json:"budgetTier"`
	CategoryID     *string  `json:"categoryId"`
	ExcludeFoodIDs []string `json:"excludeFoodIds"`
}

func (h *Handler) startMatching(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req startMatchingRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
			return
		}
	}

	session, err := h.service.StartMatching(r.Context(), middleware.GetUserID(r.Context()), application.StartMatchingInput{
		BudgetTier: req.BudgetTier,
		CategoryID: req.CategoryID,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"session": session})
}

func (h *Handler) getSession(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")
	session, err := h.service.GetSession(r.Context(), sessionID, middleware.GetUserID(r.Context()))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"session": session})
}

func (h *Handler) selectFood(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req selectFoodRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	sessionID := chi.URLParam(r, "sessionID")
	session, err := h.service.SelectFood(r.Context(), sessionID, req.FoodID, middleware.GetUserID(r.Context()))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"session": session})
}

func (h *Handler) runTerserah(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req terserahRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
			return
		}
	}

	resp, err := h.service.RunTerserah(r.Context(), middleware.GetUserID(r.Context()), application.TerserahInput{
		BudgetTier:     req.BudgetTier,
		CategoryID:     req.CategoryID,
		ExcludeFoodIDs: req.ExcludeFoodIDs,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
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
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Filter budget atau parameter tidak valid", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ROOM_OR_SESSION_NOT_FOUND", "Kamu belum tergabung di ruang makan aktif atau sesi tidak ditemukan", nil)
	case errors.Is(err, sharederr.ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Kamu tidak memiliki akses ke sesi ruang ini", nil)
	default:
		slog.Error("matching internal error", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
	}
}
