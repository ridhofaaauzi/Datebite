package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/datebite/backend/internal/app"
	"github.com/datebite/backend/internal/config"
	"github.com/datebite/backend/internal/platform/logger"
)

func TestHealthEndpoints(t *testing.T) {
	cfg := config.Config{
		Env:            "test",
		Port:           "8080",
		FrontendOrigin: "http://localhost:5173",
	}
	application, err := app.New(context.Background(), cfg, logger.New("test"))
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}
	defer application.Close()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	application.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /healthz, got %d", rec.Code)
	}
}
