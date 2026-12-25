package app

import (
	"net/http"
	"time"

	"github.com/datebite/backend/internal/middleware"
	historyhttp "github.com/datebite/backend/internal/modules/history/delivery/http"
	identityhttp "github.com/datebite/backend/internal/modules/identity/delivery/http"
	matchinghttp "github.com/datebite/backend/internal/modules/matching/delivery/http"
	partnerhttp "github.com/datebite/backend/internal/modules/partner/delivery/http"
	preferencehttp "github.com/datebite/backend/internal/modules/preference/delivery/http"
	restauranthttp "github.com/datebite/backend/internal/modules/restaurant/delivery/http"
	wishlisthttp "github.com/datebite/backend/internal/modules/wishlist/delivery/http"
	"github.com/datebite/backend/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
)

func (a *App) buildRoutes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(a.log))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(a.cfg.FrontendOrigin))
	r.Use(middleware.Logging(a.log))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"service": "datebite-api",
			"time":    a.clock.Now(),
		})
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "not_configured"
		if a.db != nil {
			if err := a.db.Ping(r.Context()); err != nil {
				httpx.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database tidak dapat dijangkau", nil)
				return
			}
			dbStatus = "ok"
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ready",
			"db":     dbStatus,
		})
	})

	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	requireAuth := middleware.RequireAuth(a.tokenManager.VerifyAccessToken)
	secureCookie := a.cfg.Env == "production"

	r.Route("/api/v1", func(v1 chi.Router) {
		if a.cfg.Env != "test" {
			v1.Use(middleware.RateLimit(120, time.Minute))
		}
		identityhttp.NewHandler(a.identityService, requireAuth, a.cfg.JWTRefreshTTL, secureCookie, a.cfg.CookieSameSite, a.cfg.BaseURL).RegisterRoutes(v1)
		partnerhttp.NewHandler(a.partnerService, requireAuth).RegisterRoutes(v1)
		preferencehttp.NewHandler(a.preferenceService, requireAuth).RegisterRoutes(v1)
		matchinghttp.NewHandler(a.matchingService, requireAuth, a.tokenManager.VerifyAccessToken).RegisterRoutes(v1)
		restauranthttp.NewHandler(a.restaurantService, requireAuth).RegisterRoutes(v1)
		wishlisthttp.NewHandler(a.wishlistService, requireAuth).RegisterRoutes(v1)
		historyhttp.NewHandler(a.historyService, requireAuth).RegisterRoutes(v1)
	})

	return r
}
