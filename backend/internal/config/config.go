package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env                string
	Port               string
	BaseURL            string
	FrontendOrigin     string
	DatabaseURL        string
	RedisURL           string
	JWTAccessSecret    string
	JWTRefreshSecret   string
	JWTAccessTTL       time.Duration
	JWTRefreshTTL      time.Duration
	CookieSameSite     string
	RestaurantProvider string
	GooglePlacesAPIKey string
	GeminiAPIKey       string
	GeminiModel        string
	SMTPHost           string
	SMTPPort           int
	SMTPUser           string
	SMTPPass           string
	SMTPFrom           string
}

func Load() (Config, error) {
	// Auto-load .env from current directory or parent directories up to monorepo root
	loadDotEnv(".env", "../.env", "../../.env", "../../../.env")

	accessTTLMin := envInt("JWT_ACCESS_TTL_MINUTES", 15)
	refreshTTLHours := envInt("JWT_REFRESH_TTL_HOURS", 168)

	cfg := Config{
		Env:                envString("APP_ENV", "development"),
		Port:               envString("APP_PORT", "8080"),
		BaseURL:            strings.TrimRight(envString("APP_BASE_URL", "http://localhost:8080"), "/"),
		FrontendOrigin:     envString("FRONTEND_ORIGIN", "http://localhost:5173"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		RedisURL:           os.Getenv("REDIS_URL"),
		JWTAccessSecret:    envString("JWT_ACCESS_SECRET", "dev-access-secret-change-in-prod"),
		JWTRefreshSecret:   envString("JWT_REFRESH_SECRET", "dev-refresh-secret-change-in-prod"),
		JWTAccessTTL:       time.Duration(accessTTLMin) * time.Minute,
		JWTRefreshTTL:      time.Duration(refreshTTLHours) * time.Hour,
		CookieSameSite:     strings.ToLower(envString("COOKIE_SAME_SITE", "lax")),
		RestaurantProvider: envString("RESTAURANT_PROVIDER", "mock"),
		GooglePlacesAPIKey: os.Getenv("GOOGLE_PLACES_API_KEY"),
		GeminiAPIKey:       os.Getenv("GEMINI_API_KEY"),
		GeminiModel:        envString("GEMINI_MODEL", "gemini-2.0-flash"),
		SMTPHost:           os.Getenv("SMTP_HOST"),
		SMTPPort:           envInt("SMTP_PORT", 587),
		SMTPUser:           os.Getenv("SMTP_USER"),
		SMTPPass:           os.Getenv("SMTP_PASS"),
		SMTPFrom:           envString("SMTP_FROM", "DateBite <noreply@datebite.local>"),
	}

	if cfg.Env == "production" {
		if cfg.DatabaseURL == "" {
			return Config{}, fmt.Errorf("DATABASE_URL is required in production")
		}
		if cfg.JWTAccessSecret == "dev-access-secret-change-in-prod" || cfg.JWTRefreshSecret == "dev-refresh-secret-change-in-prod" {
			return Config{}, fmt.Errorf("JWT secrets must be explicitly set in production")
		}
	}

	return cfg, nil
}

func loadDotEnv(paths ...string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.TrimSpace(val)
			val = strings.Trim(val, `"'`)
			if key != "" && os.Getenv(key) == "" {
				_ = os.Setenv(key, val)
			}
		}
		_ = f.Close()
		return
	}
}

func envString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}
