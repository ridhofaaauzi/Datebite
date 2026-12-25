package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/matching/application"
	"github.com/datebite/backend/internal/platform/httpx"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service     *application.Service
	authMW      func(http.Handler) http.Handler
	verifyToken func(string) (string, error)
}

func NewHandler(service *application.Service, authMW func(http.Handler) http.Handler, verifyToken func(string) (string, error)) *Handler {
	return &Handler{
		service:     service,
		authMW:      authMW,
		verifyToken: verifyToken,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/matching", func(r chi.Router) {
		// SSE stream supports ?token= query param because EventSource cannot set Authorization header
		r.Get("/rooms/events", h.streamRoomEvents)

		r.Group(func(r chi.Router) {
			if h.authMW != nil {
				r.Use(h.authMW)
			}
			r.Post("/sessions", h.startMatching)
			r.Get("/sessions/{sessionID}", h.getSession)
			r.Post("/sessions/{sessionID}/select", h.selectFood)
			r.Post("/sessions/{sessionID}/vote", h.voteFood)
			r.Post("/terserah", h.runTerserah)
			r.Post("/ai-recommend", h.aiRecommend)
		})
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

type aiRecommendRequest struct {
	Prompt string `json:"prompt"`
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

	userID := middleware.GetUserID(r.Context())
	session, err := h.service.StartMatching(r.Context(), userID, application.StartMatchingInput{
		BudgetTier: req.BudgetTier,
		CategoryID: req.CategoryID,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.service.Hub().Publish(application.RoomEvent{
		Type:      "session_started",
		RoomID:    session.RoomID,
		SessionID: session.ID,
		ActorID:   userID,
		Message:   "Sesi Food Matching baru dimulai!",
	})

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
	userID := middleware.GetUserID(r.Context())
	session, err := h.service.SelectFood(r.Context(), sessionID, req.FoodID, userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.service.Hub().Publish(application.RoomEvent{
		Type:      "match_found",
		RoomID:    session.RoomID,
		SessionID: session.ID,
		FoodID:    req.FoodID,
		ActorID:   userID,
		Message:   "Pilihan makanan telah disepakati!",
	})

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"session": session})
}

func (h *Handler) voteFood(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req selectFoodRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	sessionID := chi.URLParam(r, "sessionID")
	res, err := h.service.CastCollaborativeVote(r.Context(), sessionID, req.FoodID, middleware.GetUserID(r.Context()))
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, res)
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

func (h *Handler) aiRecommend(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req aiRecommendRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	resp, err := h.service.RecommendByAI(r.Context(), middleware.GetUserID(r.Context()), req.Prompt)
	if err != nil {
		h.handleError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) streamRoomEvents(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	token := r.URL.Query().Get("token")
	if token == "" || h.verifyToken == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token diperlukan untuk live stream", nil)
		return
	}
	userID, err := h.verifyToken(token)
	if err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid", nil)
		return
	}

	roomID, err := h.service.ActiveRoomID(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.WriteError(w, http.StatusInternalServerError, "SSE_UNSUPPORTED", "Streaming tidak didukung", nil)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "event: connected\ndata: {\"roomId\":%q}\n\n", roomID)
	flusher.Flush()

	ch, unsubscribe := h.service.Hub().Subscribe(roomID)
	defer unsubscribe()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case evt, open := <-ch:
			if !open {
				return
			}
			b, err := json.Marshal(evt)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", evt.Type, b)
			flusher.Flush()
		}
	}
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
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input atau filter tidak valid", nil)
	case errors.Is(err, sharederr.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ROOM_OR_SESSION_NOT_FOUND", "Kamu belum tergabung di ruang makan aktif atau sesi tidak ditemukan", nil)
	case errors.Is(err, sharederr.ErrForbidden):
		httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "Kamu tidak memiliki akses ke sesi ruang ini", nil)
	default:
		slog.Error("matching internal error", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
	}
}
