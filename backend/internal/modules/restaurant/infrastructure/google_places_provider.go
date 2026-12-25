package infrastructure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/datebite/backend/internal/modules/restaurant/domain"
)

const googlePlacesSearchURL = "https://places.googleapis.com/v1/places:searchText"

// GooglePlacesProvider queries Google Places API (New) when GOOGLE_PLACES_API_KEY is configured.
type GooglePlacesProvider struct {
	apiKey string
	client *http.Client
}

func NewGooglePlacesProvider(apiKey string) *GooglePlacesProvider {
	return &GooglePlacesProvider{
		apiKey: apiKey,
		client: &http.Client{Timeout: 6 * time.Second},
	}
}

func (p *GooglePlacesProvider) Name() string { return "google_places" }

type googlePlacesResponse struct {
	Places []struct {
		ID          string `json:"id"`
		DisplayName struct {
			Text string `json:"text"`
		} `json:"displayName"`
		FormattedAddress string `json:"formattedAddress"`
		Location         struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
		Rating        *float64 `json:"rating"`
		PriceLevel    string   `json:"priceLevel"`
		GoogleMapsURI string   `json:"googleMapsUri"`
		Types         []string `json:"types"`
	} `json:"places"`
}

func (p *GooglePlacesProvider) Search(ctx context.Context, query domain.SearchQuery) ([]domain.Restaurant, error) {
	textQuery := strings.TrimSpace(query.Food)
	if textQuery == "" {
		textQuery = "restoran"
	} else {
		textQuery = "restoran " + textQuery
	}

	payload := map[string]any{
		"textQuery":      textQuery,
		"languageCode":   "id",
		"maxResultCount": 15,
	}
	if query.Latitude != nil && query.Longitude != nil {
		radius := 5000.0
		if query.RadiusKm != nil && *query.RadiusKm > 0 {
			radius = *query.RadiusKm * 1000
		}
		payload["locationBias"] = map[string]any{
			"circle": map[string]any{
				"center": map[string]float64{
					"latitude":  *query.Latitude,
					"longitude": *query.Longitude,
				},
				"radius": radius,
			},
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googlePlacesSearchURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", p.apiKey)
	req.Header.Set("X-Goog-FieldMask", "places.id,places.displayName,places.formattedAddress,places.location,places.rating,places.priceLevel,places.googleMapsUri,places.types")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google places request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google places status %d", resp.StatusCode)
	}

	var parsed googlePlacesResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode google places json: %w", err)
	}

	results := make([]domain.Restaurant, 0, len(parsed.Places))
	for _, pl := range parsed.Places {
		budgetTier, priceLabel := mapGooglePriceLevel(pl.PriceLevel)
		if query.BudgetTier != nil && budgetTier > *query.BudgetTier {
			continue
		}
		mapsURL := pl.GoogleMapsURI
		if mapsURL == "" {
			mapsURL = fmt.Sprintf("https://www.google.com/maps/dir/?api=1&destination=%.6f,%.6f", pl.Location.Latitude, pl.Location.Longitude)
		}
		tags := []string{}
		if query.Food != "" {
			tags = append(tags, strings.ToLower(strings.TrimSpace(query.Food)))
		}
		results = append(results, domain.Restaurant{
			ExternalProvider: "google_places",
			ExternalID:       pl.ID,
			Name:             pl.DisplayName.Text,
			Address:          pl.FormattedAddress,
			Latitude:         pl.Location.Latitude,
			Longitude:        pl.Location.Longitude,
			BudgetTier:       budgetTier,
			PriceRangeLabel:  &priceLabel,
			Rating:           pl.Rating,
			GoogleMapsURL:    mapsURL,
			FoodTags:         tags,
		})
	}
	return results, nil
}

func mapGooglePriceLevel(level string) (int, string) {
	switch level {
	case "PRICE_LEVEL_INEXPENSIVE":
		return 1, "< Rp50.000"
	case "PRICE_LEVEL_MODERATE":
		return 2, "Rp50.000–Rp100.000"
	case "PRICE_LEVEL_EXPENSIVE":
		return 3, "Rp100.000–Rp200.000"
	case "PRICE_LEVEL_VERY_EXPENSIVE":
		return 4, "> Rp200.000"
	default:
		return 2, "Rp50.000–Rp100.000"
	}
}
