package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/datebite/backend/internal/config"
	historyapp "github.com/datebite/backend/internal/modules/history/application"
	historyinfra "github.com/datebite/backend/internal/modules/history/infrastructure"
	identityapp "github.com/datebite/backend/internal/modules/identity/application"
	identitydom "github.com/datebite/backend/internal/modules/identity/domain"
	identityinfra "github.com/datebite/backend/internal/modules/identity/infrastructure"
	matchingapp "github.com/datebite/backend/internal/modules/matching/application"
	matchinginfra "github.com/datebite/backend/internal/modules/matching/infrastructure"
	partnerapp "github.com/datebite/backend/internal/modules/partner/application"
	partnerinfra "github.com/datebite/backend/internal/modules/partner/infrastructure"
	preferenceapp "github.com/datebite/backend/internal/modules/preference/application"
	preferenceinfra "github.com/datebite/backend/internal/modules/preference/infrastructure"
	restaurantapp "github.com/datebite/backend/internal/modules/restaurant/application"
	restaurantdom "github.com/datebite/backend/internal/modules/restaurant/domain"
	restaurantinfra "github.com/datebite/backend/internal/modules/restaurant/infrastructure"
	wishlistapp "github.com/datebite/backend/internal/modules/wishlist/application"
	wishlistinfra "github.com/datebite/backend/internal/modules/wishlist/infrastructure"
	"github.com/datebite/backend/internal/platform/clock"
	"github.com/datebite/backend/internal/platform/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	cfg               config.Config
	log               *slog.Logger
	clock             clock.Clock
	db                *pgxpool.Pool
	tokenManager      *identityinfra.JWTTokenManager
	identityService   *identityapp.Service
	partnerService    *partnerapp.Service
	preferenceService *preferenceapp.Service
	matchingService   *matchingapp.Service
	restaurantService *restaurantapp.Service
	wishlistService   *wishlistapp.Service
	historyService    *historyapp.Service
	router            http.Handler
}

func New(ctx context.Context, cfg config.Config, log *slog.Logger) (*App, error) {
	clk := clock.NewSystemClock()
	tokenMgr := identityinfra.NewJWTTokenManager(cfg.JWTAccessSecret, cfg.JWTAccessTTL, clk)

	var pool *pgxpool.Pool
	var identitySvc *identityapp.Service
	var partnerSvc *partnerapp.Service
	var preferenceSvc *preferenceapp.Service
	var matchingSvc *matchingapp.Service
	var restaurantSvc *restaurantapp.Service
	var wishlistSvc *wishlistapp.Service
	var historySvc *historyapp.Service

	if cfg.DatabaseURL != "" {
		var err error
		pool, err = database.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, err
		}
		log.Info("connected to postgresql")

		userRepo := identityinfra.NewPostgresUserRepository(pool)
		refreshRepo := identityinfra.NewPostgresRefreshTokenRepository(pool)
		resetRepo := identityinfra.NewPostgresPasswordResetRepository(pool)
		hasher := identityinfra.NewBcryptHasher()
		var mailer identitydom.EmailSender = identityinfra.NewLogMailer(log)
		if cfg.SMTPHost != "" {
			mailer = identityinfra.NewSMTPMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
			log.Info("smtp mailer enabled", "host", cfg.SMTPHost, "port", cfg.SMTPPort)
		}
		identitySvc = identityapp.NewService(userRepo, refreshRepo, hasher, tokenMgr, clk, cfg.JWTRefreshTTL).
			WithPasswordReset(resetRepo, mailer, cfg.FrontendOrigin)

		partnerRepo := partnerinfra.NewPostgresRepository(pool)
		partnerSvc = partnerapp.NewService(partnerRepo)

		prefRepo := preferenceinfra.NewPostgresRepository(pool)
		preferenceSvc = preferenceapp.NewService(prefRepo)

		matchingRepo := matchinginfra.NewPostgresRepository(pool)
		if cfg.GeminiAPIKey != "" {
			geminiExt := matchinginfra.NewGeminiExtractor(cfg.GeminiAPIKey, cfg.GeminiModel)
			matchingSvc = matchingapp.NewService(matchingRepo, geminiExt)
			log.Info("ai recommender enabled", "engine", "gemini", "model", cfg.GeminiModel)
		} else {
			matchingSvc = matchingapp.NewService(matchingRepo)
		}

		restaurantRepo := restaurantinfra.NewPostgresRepository(pool)
		var extProvider restaurantdom.ExternalProvider
		switch cfg.RestaurantProvider {
		case "google":
			if cfg.GooglePlacesAPIKey != "" {
				extProvider = restaurantinfra.NewGooglePlacesProvider(cfg.GooglePlacesAPIKey)
				log.Info("restaurant provider enabled", "provider", "google_places")
			} else {
				log.Warn("RESTAURANT_PROVIDER=google but GOOGLE_PLACES_API_KEY is empty; falling back to osm")
				extProvider = restaurantinfra.NewOverpassProvider()
			}
		case "osm":
			extProvider = restaurantinfra.NewOverpassProvider()
			log.Info("restaurant provider enabled", "provider", "osm")
		default:
			log.Info("restaurant provider enabled", "provider", "local")
		}
		restaurantSvc = restaurantapp.NewService(restaurantRepo, extProvider, log)

		wishlistRepo := wishlistinfra.NewPostgresRepository(pool)
		wishlistSvc = wishlistapp.NewService(wishlistRepo)

		historyRepo := historyinfra.NewPostgresRepository(pool)
		historySvc = historyapp.NewService(historyRepo)
	} else {
		log.Warn("DATABASE_URL is empty; starting without active database connection")
	}

	a := &App{
		cfg:               cfg,
		log:               log,
		clock:             clk,
		db:                pool,
		tokenManager:      tokenMgr,
		identityService:   identitySvc,
		partnerService:    partnerSvc,
		preferenceService: preferenceSvc,
		matchingService:   matchingSvc,
		restaurantService: restaurantSvc,
		wishlistService:   wishlistSvc,
		historyService:    historySvc,
	}
	a.router = a.buildRoutes()

	return a, nil
}

func (a *App) Router() http.Handler {
	return a.router
}

func (a *App) Close() {
	if a.db != nil {
		a.db.Close()
	}
}
