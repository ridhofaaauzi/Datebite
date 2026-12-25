package domain

import "context"

type Restaurant struct {
	ID               string   `json:"id"`
	ExternalProvider string   `json:"-"`
	ExternalID       string   `json:"-"`
	Name             string   `json:"name"`
	Address          string   `json:"address"`
	Latitude         float64  `json:"latitude"`
	Longitude        float64  `json:"longitude"`
	BudgetTier       int      `json:"budgetTier"`
	PriceRangeLabel  *string  `json:"priceRangeLabel,omitempty"`
	Rating           *float64 `json:"rating,omitempty"`
	DistanceKm       *float64 `json:"distanceKm,omitempty"`
	GoogleMapsURL    string   `json:"googleMapsUrl"`
	FoodTags         []string `json:"foodTags"`
}

type SearchQuery struct {
	Food       string
	BudgetTier *int
	Latitude   *float64
	Longitude  *float64
	RadiusKm   *float64
}

type Repository interface {
	SearchLocal(ctx context.Context, query SearchQuery) ([]Restaurant, error)
	FindByID(ctx context.Context, id string) (*Restaurant, error)
	UpsertExternal(ctx context.Context, items []Restaurant) ([]Restaurant, error)
}

// ExternalProvider represents an optional third-party places adapter (e.g. OpenStreetMap Overpass or Google Places API).
// When unavailable or returning an error, the service falls back gracefully to local cached/seeded data (NFR-07).
type ExternalProvider interface {
	Name() string
	Search(ctx context.Context, query SearchQuery) ([]Restaurant, error)
}
