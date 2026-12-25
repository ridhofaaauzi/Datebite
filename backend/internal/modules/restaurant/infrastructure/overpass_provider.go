package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/datebite/backend/internal/modules/restaurant/domain"
)

const defaultOverpassURL = "https://overpass-api.de/api/interpreter"

// OverpassProvider queries real nearby restaurants from OpenStreetMap (free, no API key required).
type OverpassProvider struct {
	endpoint string
	client   *http.Client
}

func NewOverpassProvider() *OverpassProvider {
	return &OverpassProvider{
		endpoint: defaultOverpassURL,
		client:   &http.Client{Timeout: 7 * time.Second},
	}
}

func (p *OverpassProvider) Name() string { return "osm" }

type overpassResponse struct {
	Elements []struct {
		Type   string            `json:"type"`
		ID     int64             `json:"id"`
		Lat    float64           `json:"lat"`
		Lon    float64           `json:"lon"`
		Center *struct {
			Lat float64 `json:"lat"`
			Lon float64 `json:"lon"`
		} `json:"center"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

func (p *OverpassProvider) Search(ctx context.Context, query domain.SearchQuery) ([]domain.Restaurant, error) {
	// Overpass requires user coordinates to find real nearby places
	if query.Latitude == nil || query.Longitude == nil {
		return nil, nil
	}

	radiusMeters := 4000
	if query.RadiusKm != nil && *query.RadiusKm > 0 {
		radiusMeters = int(*query.RadiusKm * 1000)
		if radiusMeters > 10000 {
			radiusMeters = 10000
		}
	}

	ql := fmt.Sprintf(`[out:json][timeout:6];
(
  node["amenity"~"restaurant|cafe|fast_food|food_court"](around:%d,%.6f,%.6f);
  way["amenity"~"restaurant|cafe|fast_food|food_court"](around:%d,%.6f,%.6f);
);
out center 40;`, radiusMeters, *query.Latitude, *query.Longitude, radiusMeters, *query.Latitude, *query.Longitude)

	form := url.Values{}
	form.Set("data", ql)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "DateBite-MVP/1.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("overpass request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("overpass status %d", resp.StatusCode)
	}

	var parsed overpassResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode overpass json: %w", err)
	}

	keyword := strings.ToLower(strings.TrimSpace(query.Food))
	results := make([]domain.Restaurant, 0, len(parsed.Elements))

	for _, el := range parsed.Elements {
		name := strings.TrimSpace(el.Tags["name"])
		if name == "" {
			continue
		}

		lat, lng := el.Lat, el.Lon
		if lat == 0 && lng == 0 && el.Center != nil {
			lat, lng = el.Center.Lat, el.Center.Lon
		}
		if lat == 0 && lng == 0 {
			continue
		}

		tags := extractOSMTags(el.Tags)
		if keyword != "" && !matchesKeyword(name, tags, keyword) {
			continue
		}

		address := buildOSMAddress(el.Tags)
		budgetTier, priceLabel := inferOSMBudget(el.Tags["amenity"])

		if query.BudgetTier != nil && budgetTier > *query.BudgetTier {
			continue
		}

		results = append(results, domain.Restaurant{
			ExternalProvider: "osm",
			ExternalID:       fmt.Sprintf("%s-%d", el.Type, el.ID),
			Name:             name,
			Address:          address,
			Latitude:         lat,
			Longitude:        lng,
			BudgetTier:       budgetTier,
			PriceRangeLabel:  &priceLabel,
			GoogleMapsURL:    fmt.Sprintf("https://www.google.com/maps/dir/?api=1&destination=%.6f,%.6f", lat, lng),
			FoodTags:         tags,
		})
	}

	return results, nil
}

func extractOSMTags(tags map[string]string) []string {
	out := make([]string, 0, 4)
	if cuisine := tags["cuisine"]; cuisine != "" {
		for _, part := range strings.Split(cuisine, ";") {
			cleaned := strings.TrimSpace(strings.ReplaceAll(part, "_", " "))
			if cleaned != "" {
				out = append(out, strings.ToLower(cleaned))
			}
		}
	}
	if amenity := tags["amenity"]; amenity != "" {
		out = append(out, strings.ReplaceAll(amenity, "_", " "))
	}
	return out
}

func matchesKeyword(name string, tags []string, keyword string) bool {
	if strings.Contains(strings.ToLower(name), keyword) {
		return true
	}
	for _, t := range tags {
		if strings.Contains(t, keyword) || strings.Contains(keyword, t) {
			return true
		}
	}
	return false
}

func buildOSMAddress(tags map[string]string) string {
	parts := make([]string, 0, 3)
	if street := strings.TrimSpace(tags["addr:street"]); street != "" {
		if house := strings.TrimSpace(tags["addr:housenumber"]); house != "" {
			parts = append(parts, street+" No. "+house)
		} else {
			parts = append(parts, street)
		}
	}
	if suburb := strings.TrimSpace(tags["addr:suburb"]); suburb != "" {
		parts = append(parts, suburb)
	}
	if city := strings.TrimSpace(tags["addr:city"]); city != "" {
		parts = append(parts, city)
	}
	if len(parts) == 0 {
		return "Sekitar lokasi Anda (OpenStreetMap)"
	}
	return strings.Join(parts, ", ")
}

func inferOSMBudget(amenity string) (int, string) {
	switch amenity {
	case "fast_food", "food_court":
		return 1, "Rp20.000–Rp50.000"
	case "cafe":
		return 2, "Rp40.000–Rp95.000"
	default:
		return 2, "Rp45.000–Rp100.000"
	}
}
