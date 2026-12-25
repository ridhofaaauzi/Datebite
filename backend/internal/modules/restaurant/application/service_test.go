package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/datebite/backend/internal/modules/restaurant/application"
	"github.com/datebite/backend/internal/modules/restaurant/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type stubRepo struct {
	items []domain.Restaurant
}

func (s *stubRepo) SearchLocal(_ context.Context, _ domain.SearchQuery) ([]domain.Restaurant, error) {
	cp := make([]domain.Restaurant, len(s.items))
	copy(cp, s.items)
	return cp, nil
}

func (s *stubRepo) FindByID(_ context.Context, id string) (*domain.Restaurant, error) {
	for _, r := range s.items {
		if r.ID == id {
			cp := r
			return &cp, nil
		}
	}
	return nil, sharederr.ErrNotFound
}

func (s *stubRepo) UpsertExternal(_ context.Context, items []domain.Restaurant) ([]domain.Restaurant, error) {
	for i := range items {
		items[i].ID = "cached-uuid"
	}
	return items, nil
}

type failingProvider struct{}

func (failingProvider) Name() string { return "mock_ext" }
func (failingProvider) Search(_ context.Context, _ domain.SearchQuery) ([]domain.Restaurant, error) {
	return nil, errors.New("places API timeout")
}

func TestRestaurantSearch_DistanceSortAndGracefulFallback(t *testing.T) {
	repo := &stubRepo{
		items: []domain.Restaurant{
			{ID: "far", Name: "Resto Jauh", Latitude: -6.1225, Longitude: 106.8422, BudgetTier: 2},
			{ID: "near", Name: "Resto Dekat", Latitude: -6.2607, Longitude: 106.8133, BudgetTier: 1},
		},
	}

	svc := application.NewService(repo, failingProvider{}, nil)

	userLat := -6.2600
	userLng := 106.8130
	res, err := svc.Search(context.Background(), domain.SearchQuery{
		Food:      "bakso",
		Latitude:  &userLat,
		Longitude: &userLng,
	})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if !res.FallbackUsed {
		t.Fatalf("expected FallbackUsed=true when external provider fails (NFR-07)")
	}
	if len(res.Restaurants) != 2 {
		t.Fatalf("expected 2 restaurants, got %d", len(res.Restaurants))
	}
	if res.Restaurants[0].ID != "near" {
		t.Fatalf("expected closest restaurant first, got %s", res.Restaurants[0].ID)
	}
	if res.Restaurants[0].DistanceKm == nil || *res.Restaurants[0].DistanceKm > 1.0 {
		t.Fatalf("expected distance < 1km, got %v", res.Restaurants[0].DistanceKm)
	}
}
