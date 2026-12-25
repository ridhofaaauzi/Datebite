package application

import (
	"context"
	"strings"

	"github.com/datebite/backend/internal/modules/preference/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListCatalog(ctx context.Context) ([]domain.FoodCategory, []domain.Food, error) {
	return s.repo.ListCategoriesAndFoods(ctx)
}

func (s *Service) GetPreferences(ctx context.Context, userID string) (*domain.UserPreferences, error) {
	return s.repo.GetUserPreferences(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, spiceTolerance *int, items []domain.UserFoodPreference) (*domain.UserPreferences, error) {
	if spiceTolerance != nil && (*spiceTolerance < 0 || *spiceTolerance > 3) {
		return nil, sharederr.ErrValidation
	}

	dedup := make([]domain.UserFoodPreference, 0, len(items))
	seen := make(map[string]int, len(items))
	for _, item := range items {
		foodID := strings.TrimSpace(item.FoodID)
		if foodID == "" || !item.Preference.IsValid() {
			return nil, sharederr.ErrValidation
		}
		if idx, exists := seen[foodID]; exists {
			dedup[idx].Preference = item.Preference
		} else {
			seen[foodID] = len(dedup)
			dedup = append(dedup, domain.UserFoodPreference{
				FoodID:     foodID,
				Preference: item.Preference,
			})
		}
	}

	return s.repo.SaveUserPreferences(ctx, userID, spiceTolerance, dedup)
}
