package domain

import "context"

type PreferenceLevel string

const (
	PreferenceLike    PreferenceLevel = "like"
	PreferenceDislike PreferenceLevel = "dislike"
	PreferenceNeutral PreferenceLevel = "neutral"
)

func (p PreferenceLevel) IsValid() bool {
	return p == PreferenceLike || p == PreferenceDislike || p == PreferenceNeutral
}

type FoodCategory struct {
	ID   string  `json:"id"`
	Slug string  `json:"slug"`
	Name string  `json:"name"`
	Icon *string `json:"icon,omitempty"`
}

type Food struct {
	ID                string  `json:"id"`
	CategoryID        string  `json:"categoryId"`
	CategoryName      string  `json:"categoryName"`
	Slug              string  `json:"slug"`
	Name              string  `json:"name"`
	Description       *string `json:"description,omitempty"`
	SpiceLevel        int     `json:"spiceLevel"`
	BudgetTier        int     `json:"budgetTier"`
	EstimatedMinPrice int     `json:"estimatedMinPrice"`
	EstimatedMaxPrice int     `json:"estimatedMaxPrice"`
}

type UserFoodPreference struct {
	FoodID     string          `json:"foodId"`
	Preference PreferenceLevel `json:"preference"`
}

type UserPreferences struct {
	SpiceTolerance int                  `json:"spiceTolerance"`
	Items          []UserFoodPreference `json:"items"`
}

type Repository interface {
	ListCategoriesAndFoods(ctx context.Context) ([]FoodCategory, []Food, error)
	GetUserPreferences(ctx context.Context, userID string) (*UserPreferences, error)
	SaveUserPreferences(ctx context.Context, userID string, spiceTolerance *int, items []UserFoodPreference) (*UserPreferences, error)
}
