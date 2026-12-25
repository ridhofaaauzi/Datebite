package http

import (
	"errors"
	"net/http"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/wishlist/application"
	"github.com/datebite/backend/internal/modules/wishlist/domain"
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
	r.Route("/wishlists", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Get("/", h.list)
		r.Post("/", h.add)
		r.Delete("/{wishlistID}", h.delete)
	})
}

type addWishlistRequest struct {
	RestaurantID string  `json:"restaurantId"`
	Shared       bool    `json:"shared"`
	Notes        *string `json:"notes"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	scope := r.URL.Query().Get("scope")
	items, err := h.service.List(r.Context(), middleware.GetUserID(r.Context()), scope)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"wishlists": items})
}

func (h *Handler) add(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req addWishlistRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	item, err := h.service.Add(r.Context(), domain.AddWishlistInput{
		UserID:       middleware.GetUserID(r.Context()),
		RestaurantID: req.RestaurantID,
		Shared:       req.Shared,
		Notes:        req.Notes,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"wishlist": item})
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	if err := h.service.Delete(r.Context(), chi.URLParam(r, "wishlistID"), middleware.GetUserID(r.Context())); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input wishlist tidak valid", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ROOM_REQUIRED", "Hubungkan ruang bersama dulu untuk menyimpan wishlist bersama", nil)
	case errors.Is(err, sharederr.ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Kamu tidak berhak menghapus wishlist ini", nil)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
	}
}
