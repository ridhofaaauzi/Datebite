package application

import (
	"context"
	"log/slog"
	"math"
	"sort"
	"strings"

	"github.com/datebite/backend/internal/modules/restaurant/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type SearchResult struct {
	Restaurants  []domain.Restaurant `json:"restaurants"`
	Source       string              `json:"source"`
	FallbackUsed bool                `json:"fallbackUsed"`
}

type Service struct {
	repo     domain.Repository
	external domain.ExternalProvider
	log      *slog.Logger
}

func NewService(repo domain.Repository, external domain.ExternalProvider, log *slog.Logger) *Service {
	return &Service{
		repo:     repo,
		external: external,
		log:      log,
	}
}

func (s *Service) Search(ctx context.Context, query domain.SearchQuery) (*SearchResult, error) {
	if query.BudgetTier != nil && (*query.BudgetTier < 1 || *query.BudgetTier > 4) {
		return nil, sharederr.ErrValidation
	}
	query.Food = strings.TrimSpace(query.Food)

	var list []domain.Restaurant
	source := "local"
	fallbackUsed := false

	if s.external != nil {
		extRes, err := s.external.Search(ctx, query)
		if err != nil {
			if s.log != nil {
				s.log.Warn("external restaurant provider failed, falling back to local cache",
					"provider", s.external.Name(),
					"error", err,
				)
			}
			fallbackUsed = true
		} else if len(extRes) > 0 {
			cached, cacheErr := s.repo.UpsertExternal(ctx, extRes)
			if cacheErr != nil {
				if s.log != nil {
					s.log.Warn("failed to cache external restaurants, falling back to local", "error", cacheErr)
				}
				fallbackUsed = true
			} else {
				list = cached
				source = s.external.Name()
			}
		}
	}

	if len(list) == 0 {
		localRes, err := s.repo.SearchLocal(ctx, query)
		if err != nil {
			return nil, err
		}
		list = localRes
	}

	// Compute distance when user coordinates are provided (REST-05)
	if query.Latitude != nil && query.Longitude != nil {
		filtered := make([]domain.Restaurant, 0, len(list))
		for i := range list {
			dist := HaversineKm(*query.Latitude, *query.Longitude, list[i].Latitude, list[i].Longitude)
			rounded := math.Round(dist*10) / 10
			list[i].DistanceKm = &rounded
			if query.RadiusKm != nil && *query.RadiusKm > 0 && rounded > *query.RadiusKm {
				continue
			}
			filtered = append(filtered, list[i])
		}
		sort.SliceStable(filtered, func(i, j int) bool {
			return *filtered[i].DistanceKm < *filtered[j].DistanceKm
		})
		list = filtered
	}

	return &SearchResult{
		Restaurants:  list,
		Source:       source,
		FallbackUsed: fallbackUsed,
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Restaurant, error) {
	if strings.TrimSpace(id) == "" {
		return nil, sharederr.ErrValidation
	}
	return s.repo.FindByID(ctx, id)
}

// HaversineKm calculates great-circle distance in kilometers between two coordinates.
func HaversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}
