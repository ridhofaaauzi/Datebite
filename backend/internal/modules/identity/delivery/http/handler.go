package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/datebite/backend/internal/middleware"
	"github.com/datebite/backend/internal/modules/identity/application"
	"github.com/datebite/backend/internal/platform/httpx"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/go-chi/chi/v5"
)

const refreshCookieName = "datebite_refresh_token"

type Handler struct {
	service      *application.Service
	authMW       func(http.Handler) http.Handler
	refreshTTL   time.Duration
	secureCookie bool
	sameSiteMode http.SameSite
}

func NewHandler(
	service *application.Service,
	authMW func(http.Handler) http.Handler,
	refreshTTL time.Duration,
	secureCookie bool,
	sameSite string,
) *Handler {
	mode := http.SameSiteLaxMode
	if sameSite == "none" {
		mode = http.SameSiteNoneMode
		secureCookie = true
	}
	return &Handler{
		service:      service,
		authMW:       authMW,
		refreshTTL:   refreshTTL,
		secureCookie: secureCookie,
		sameSiteMode: mode,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.register)
		r.Post("/login", h.login)
		r.Post("/refresh", h.refresh)
		r.Post("/logout", h.logout)
	})

	r.Route("/profile", func(r chi.Router) {
		if h.authMW != nil {
			r.Use(h.authMW)
		}
		r.Get("/", h.getProfile)
		r.Put("/", h.updateProfile)
	})
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"fullName"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type updateProfileRequest struct {
	FullName       string  `json:"fullName"`
	AvatarURL      *string `json:"avatarUrl"`
	SpiceTolerance int     `json:"spiceTolerance"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req registerRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	res, err := h.service.Register(r.Context(), application.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.setRefreshCookie(w, res.RefreshToken)
	httpx.WriteJSON(w, http.StatusCreated, res)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	var req loginRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	res, err := h.service.Login(r.Context(), application.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.setRefreshCookie(w, res.RefreshToken)
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil || cookie.Value == "" {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak ditemukan, silakan login kembali", nil)
		return
	}

	res, err := h.service.Refresh(r.Context(), cookie.Value)
	if err != nil {
		h.clearRefreshCookie(w)
		h.handleError(w, err)
		return
	}

	h.setRefreshCookie(w, res.RefreshToken)
	httpx.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if h.service != nil {
		if cookie, err := r.Cookie(refreshCookieName); err == nil && cookie.Value != "" {
			_ = h.service.Logout(r.Context(), cookie.Value)
		}
	}
	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Autentikasi diperlukan", nil)
		return
	}

	user, err := h.service.GetProfile(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	if !h.ensureService(w) {
		return
	}
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Autentikasi diperlukan", nil)
		return
	}

	var req updateProfileRequest
	if err := httpx.DecodeStrictJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Format body JSON tidak valid", nil)
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), userID, application.UpdateProfileInput{
		FullName:       req.FullName,
		AvatarURL:      req.AvatarURL,
		SpiceTolerance: req.SpiceTolerance,
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *Handler) ensureService(w http.ResponseWriter) bool {
	if h.service == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database belum terhubung", nil)
		return false
	}
	return true
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, rawToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    rawToken,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: h.sameSiteMode,
		MaxAge:   int(h.refreshTTL.Seconds()),
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: h.sameSiteMode,
		MaxAge:   -1,
	})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	var valErr *application.ValidationError
	if errors.As(err, &valErr) {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data input belum sesuai", valErr.Fields)
		return
	}
	if errors.Is(err, sharederr.ErrConflict) {
		httpx.WriteError(w, http.StatusConflict, "EMAIL_EXISTS", "Email sudah terdaftar", nil)
		return
	}
	if errors.Is(err, sharederr.ErrUnauthorized) {
		httpx.WriteError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau password salah", nil)
		return
	}
	if errors.Is(err, sharederr.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Pengguna tidak ditemukan", nil)
		return
	}
	httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server", nil)
}
