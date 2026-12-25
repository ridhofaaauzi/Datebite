package http

import (
	"errors"
	"net/http"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/partner/application"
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
	r.Route("/partner-rooms", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Post("/", h.createRoom)
		r.Post("/join", h.joinRoom)
		r.Get("/current", h.getCurrentRoom)
		r.Post("/{roomID}/leave", h.leaveRoom)
	})
}

type createRoomRequest struct {
	Name string `json:"name"`
}

type joinRoomRequest struct {
	InviteCode string `json:"inviteCode"`
}

func (h *Handler) createRoom(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req createRoomRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	room, err := h.service.CreateRoom(r.Context(), middleware.GetUserID(r.Context()), req.Name)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"room": room})
}

func (h *Handler) joinRoom(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req joinRoomRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	room, err := h.service.JoinRoom(r.Context(), middleware.GetUserID(r.Context()), req.InviteCode)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"room": room})
}

func (h *Handler) getCurrentRoom(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	room, err := h.service.GetCurrentRoom(r.Context(), middleware.GetUserID(r.Context()))
	if err != nil {
		if errors.Is(err, sharederr.ErrNotFound) {
			httpx.WriteJSON(w, http.StatusOK, map[string]any{"room": nil})
			return
		}
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"room": room})
}

func (h *Handler) leaveRoom(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	roomID := chi.URLParam(r, "roomID")
	if err := h.service.LeaveRoom(r.Context(), roomID, middleware.GetUserID(r.Context())); err != nil {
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
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data input tidak valid", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "Kode undangan tidak ditemukan atau ruang sudah tidak aktif", nil)
	case errors.Is(err, sharederr.ErrRoomFull):
		httpx.WriteError(w, http.StatusConflict, "ROOM_FULL", "Ruang sudah penuh (maksimal 2 anggota)", nil)
	case errors.Is(err, sharederr.ErrConflict):
		httpx.WriteError(w, http.StatusConflict, "ALREADY_IN_ROOM", "Kamu sudah tergabung di ruang makan aktif", nil)
	case errors.Is(err, sharederr.ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Kamu bukan anggota ruang ini", nil)
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
	}
}
