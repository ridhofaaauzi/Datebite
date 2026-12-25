package http

import (
	"errors"
	"net/http"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/preference/application"
	"github.com/datebite/backend/internal/modules/preference/domain"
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
	r.Group(func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Get("/foods", h.listFoods)
		r.Route("/preferences", func(r chi.Router) {
			r.Get("/", h.getPreferences)
			r.Put("/", h.updatePreferences)
		})
	})
}

type updatePreferencesRequest struct {
	SpiceTolerance *int                        `json:"spiceTolerance"`
	Items          []domain.UserFoodPreference `json:"items"`
}

func (h *Handler) listFoods(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	categories, foods, err := h.service.ListCatalog(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat daftar makanan", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"categories": categories,
		"foods":      foods,
	})
}

func (h *Handler) getPreferences(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	prefs, err := h.service.GetPreferences(r.Context(), middleware.GetUserID(r.Context()))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat preferensi makanan", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, prefs)
}

func (h *Handler) updatePreferences(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req updatePreferencesRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	prefs, err := h.service.UpdatePreferences(r.Context(), middleware.GetUserID(r.Context()), req.SpiceTolerance, req.Items)
	if err != nil {
		if errors.Is(err, sharederr.ErrValidation) {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Preferensi makanan atau tingkat pedas tidak valid", nil)
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan preferensi", nil)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, prefs)
}

func (h *Handler) ensureService(w http.ResponseWriter) bool {
	if h.service == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database belum terhubung", nil)
		return false
	}
	return true
}
