package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/datebite/backend/internal/modules/preference/application"
	"github.com/datebite/backend/internal/modules/preference/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type memPrefRepo struct {
	spice int
	items map[string]domain.PreferenceLevel
}

func newMemPrefRepo() *memPrefRepo {
	return &memPrefRepo{spice: 1, items: map[string]domain.PreferenceLevel{}}
}

func (m *memPrefRepo) ListCategoriesAndFoods(_ context.Context) ([]domain.FoodCategory, []domain.Food, error) {
	return []domain.FoodCategory{{ID: "c1", Name: "Berkuah"}}, []domain.Food{{ID: "f1", Name: "Bakso"}}, nil
}

func (m *memPrefRepo) GetUserPreferences(_ context.Context, _ string) (*domain.UserPreferences, error) {
	items := make([]domain.UserFoodPreference, 0, len(m.items))
	for k, v := range m.items {
		items = append(items, domain.UserFoodPreference{FoodID: k, Preference: v})
	}
	return &domain.UserPreferences{SpiceTolerance: m.spice, Items: items}, nil
}

func (m *memPrefRepo) SaveUserPreferences(ctx context.Context, userID string, spice *int, items []domain.UserFoodPreference) (*domain.UserPreferences, error) {
	if spice != nil {
		m.spice = *spice
	}
	for _, it := range items {
		if it.Preference == domain.PreferenceNeutral {
			delete(m.items, it.FoodID)
		} else {
			m.items[it.FoodID] = it.Preference
		}
	}
	return m.GetUserPreferences(ctx, userID)
}

func TestUpdatePreferencesValidationAndSave(t *testing.T) {
	ctx := context.Background()
	svc := application.NewService(newMemPrefRepo())

	badSpice := 5
	if _, err := svc.UpdatePreferences(ctx, "u1", &badSpice, nil); !errors.Is(err, sharederr.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid spice level, got %v", err)
	}

	if _, err := svc.UpdatePreferences(ctx, "u1", nil, []domain.UserFoodPreference{
		{FoodID: "f1", Preference: "love"},
	}); !errors.Is(err, sharederr.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid preference value, got %v", err)
	}

	spice := 2
	res, err := svc.UpdatePreferences(ctx, "u1", &spice, []domain.UserFoodPreference{
		{FoodID: "f1", Preference: domain.PreferenceLike},
		{FoodID: "f2", Preference: domain.PreferenceDislike},
	})
	if err != nil {
		t.Fatalf("update preferences failed: %v", err)
	}
	if res.SpiceTolerance != 2 || len(res.Items) != 2 {
		t.Fatalf("unexpected preferences result: %+v", res)
	}
}
