package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/datebite/backend/internal/app"
	"github.com/datebite/backend/internal/config"
	"github.com/datebite/backend/internal/platform/database"
	"github.com/datebite/backend/internal/platform/logger"
)

func TestFullMVPFlowAndRoomIsolation(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping PostgreSQL end-to-end integration test")
	}

	ctx := context.Background()
	cfg := config.Config{
		Env:              "test",
		Port:             "8080",
		FrontendOrigin:   "http://localhost:5173",
		DatabaseURL:      dbURL,
		JWTAccessSecret:  "integration-test-access-secret",
		JWTRefreshSecret: "integration-test-refresh-secret",
		JWTAccessTTL:     15 * time.Minute,
		JWTRefreshTTL:    24 * time.Hour,
	}

	application, err := app.New(ctx, cfg, logger.New("test"))
	if err != nil {
		t.Fatalf("failed to initialize app: %v", err)
	}
	defer application.Close()

	router := application.Router()
	suffix := time.Now().UnixNano()
	emailA := fmt.Sprintf("usera_%d@datebite.test", suffix)
	emailB := fmt.Sprintf("userb_%d@datebite.test", suffix)
	emailC := fmt.Sprintf("userc_%d@datebite.test", suffix)

	// Cleanup created test users & cascaded records after test
	t.Cleanup(func() {
		pool, err := database.NewPool(context.Background(), dbURL)
		if err != nil {
			return
		}
		defer pool.Close()
		_, _ = pool.Exec(context.Background(), `
			DELETE FROM partner_rooms
			WHERE created_by IN (SELECT id FROM users WHERE email IN ($1, $2, $3))
		`, emailA, emailB, emailC)
		_, _ = pool.Exec(context.Background(), `
			DELETE FROM users WHERE email IN ($1, $2, $3)
		`, emailA, emailB, emailC)
	})

	doJSON := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatalf("encode json: %v", err)
			}
		}
		req := httptest.NewRequest(method, path, &buf)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Register User A, User B, and User C (outsider)
	register := func(name, email string) string {
		rec := doJSON(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
			"fullName": name,
			"email":    email,
			"password": "password123",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("register %s expected 201, got %d: %s", email, rec.Code, rec.Body.String())
		}
		var out struct {
			AccessToken string `json:"accessToken"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return out.AccessToken
	}

	tokenA := register("User A", emailA)
	tokenB := register("User B", emailB)
	tokenC := register("User C", emailC)

	// 2. User A creates room, User B joins, User C is blocked (BR-01, BR-10)
	rec := doJSON(http.MethodPost, "/api/v1/partner-rooms", tokenA, map[string]any{"name": "Date Malam Minggu"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create room expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var roomResp struct {
		Room struct {
			ID         string `json:"id"`
			InviteCode string `json:"inviteCode"`
		} `json:"room"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &roomResp)

	rec = doJSON(http.MethodPost, "/api/v1/partner-rooms/join", tokenB, map[string]any{"inviteCode": roomResp.Room.InviteCode})
	if rec.Code != http.StatusOK {
		t.Fatalf("user B join expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(http.MethodPost, "/api/v1/partner-rooms/join", tokenC, map[string]any{"inviteCode": roomResp.Room.InviteCode})
	if rec.Code != http.StatusConflict {
		t.Fatalf("BR-01/BR-10: expected 409 ROOM_FULL for 3rd user, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Fetch seeded foods & set preferences for A and B
	rec = doJSON(http.MethodGet, "/api/v1/foods", tokenA, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get foods expected 200, got %d", rec.Code)
	}
	var catalog struct {
		Foods []struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
		} `json:"foods"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &catalog)
	foodBySlug := map[string]string{}
	for _, f := range catalog.Foods {
		foodBySlug[f.Slug] = f.ID
	}

	baksoID := foodBySlug["bakso"]
	mieAyamID := foodBySlug["mie-ayam"]
	sushiID := foodBySlug["sushi"]
	seblakID := foodBySlug["seblak"]
	if baksoID == "" || mieAyamID == "" || sushiID == "" || seblakID == "" {
		t.Fatalf("expected seeded foods (bakso, mie-ayam, sushi, seblak) to exist")
	}

	rec = doJSON(http.MethodPut, "/api/v1/preferences", tokenA, map[string]any{
		"spiceTolerance": 3,
		"items": []map[string]string{
			{"foodId": baksoID, "preference": "like"},
			{"foodId": mieAyamID, "preference": "like"},
			{"foodId": sushiID, "preference": "dislike"},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("save prefs A expected 200, got %d", rec.Code)
	}

	rec = doJSON(http.MethodPut, "/api/v1/preferences", tokenB, map[string]any{
		"spiceTolerance": 1,
		"items": []map[string]string{
			{"foodId": baksoID, "preference": "like"},
			{"foodId": mieAyamID, "preference": "like"},
			{"foodId": seblakID, "preference": "dislike"},
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("save prefs B expected 200, got %d", rec.Code)
	}

	// 4. Start Food Matching & verify BR-03 hard-exclude
	rec = doJSON(http.MethodPost, "/api/v1/matching/sessions", tokenA, map[string]any{})
	if rec.Code != http.StatusCreated {
		t.Fatalf("start matching expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var matchResp struct {
		Session struct {
			ID      string `json:"id"`
			Results []struct {
				FoodID      string `json:"foodId"`
				MatchedBoth bool   `json:"matchedBoth"`
			} `json:"results"`
		} `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &matchResp)
	for _, item := range matchResp.Session.Results {
		if item.FoodID == sushiID || item.FoodID == seblakID {
			t.Fatalf("BR-03 violated in E2E: disliked food %s appeared", item.FoodID)
		}
	}

	// 5. Room isolation checks (BR-09, NFR-05): User C cannot read session or leave User A/B room
	rec = doJSON(http.MethodGet, "/api/v1/matching/sessions/"+matchResp.Session.ID, tokenC, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("BR-09/NFR-05: expected 403 for outsider reading session, got %d", rec.Code)
	}
	rec = doJSON(http.MethodPost, "/api/v1/partner-rooms/"+roomResp.Room.ID+"/leave", tokenC, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("BR-09/NFR-05: expected 403 for outsider leaving room, got %d", rec.Code)
	}

	// 6. Select Bakso + Run Terserah Mode
	rec = doJSON(http.MethodPost, "/api/v1/matching/sessions/"+matchResp.Session.ID+"/select", tokenA, map[string]any{
		"foodId": baksoID,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("select food expected 200, got %d", rec.Code)
	}

	rec = doJSON(http.MethodPost, "/api/v1/matching/terserah", tokenB, map[string]any{"budgetTier": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("terserah expected 200, got %d", rec.Code)
	}

	// 7. Search Restaurant -> Add Shared Wishlist -> Verify Isolation -> Record History
	rec = doJSON(http.MethodGet, "/api/v1/restaurants?food=Bakso&budget=1&lat=-6.26&lng=106.81", tokenA, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("search restaurants expected 200, got %d", rec.Code)
	}
	var restResp struct {
		Restaurants []struct {
			ID string `json:"id"`
		} `json:"restaurants"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &restResp)
	if len(restResp.Restaurants) == 0 {
		t.Fatalf("expected at least 1 Bakso restaurant")
	}
	restaurantID := restResp.Restaurants[0].ID

	rec = doJSON(http.MethodPost, "/api/v1/wishlists", tokenA, map[string]any{
		"restaurantId": restaurantID,
		"shared":       true,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add shared wishlist expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var wishResp struct {
		Wishlist struct {
			ID string `json:"id"`
		} `json:"wishlist"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &wishResp)

	// Outsider C cannot delete A & B's shared wishlist
	rec = doJSON(http.MethodDelete, "/api/v1/wishlists/"+wishResp.Wishlist.ID, tokenC, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for outsider deleting shared wishlist, got %d", rec.Code)
	}

	// Record visit & verify B can read history
	rec = doJSON(http.MethodPost, "/api/v1/history", tokenA, map[string]any{
		"restaurantId": restaurantID,
		"foodId":       baksoID,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("record history expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(http.MethodGet, "/api/v1/history", tokenB, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get history for partner B expected 200, got %d", rec.Code)
	}
}
