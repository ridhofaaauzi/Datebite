package application_test

import (
	"testing"

	"github.com/datebite/backend/internal/modules/matching/application"
	"github.com/datebite/backend/internal/modules/matching/domain"
)

func TestAIRecommendByPrompt_PRDExample(t *testing.T) {
	foods := []domain.FoodCandidate{
		{ID: "soto", CategoryID: "c1", CategoryName: "Makanan Berkuah", Name: "Soto Ayam", SpiceLevel: 0, BudgetTier: 1},
		{ID: "mie", CategoryID: "c2", CategoryName: "Nasi & Mie", Name: "Mie Ayam", SpiceLevel: 0, BudgetTier: 1},
		{ID: "seblak", CategoryID: "c1", CategoryName: "Makanan Berkuah", Name: "Seblak", SpiceLevel: 3, BudgetTier: 1},
		{ID: "steak", CategoryID: "c3", CategoryName: "Western & Steak", Name: "Steak", SpiceLevel: 0, BudgetTier: 3},
	}

	members := []domain.MemberPreferenceSnapshot{
		{UserID: "a", SpiceTolerance: 2, Likes: map[string]bool{"soto": true}, Dislikes: map[string]bool{}},
		{UserID: "b", SpiceTolerance: 1, Likes: map[string]bool{"soto": true}, Dislikes: map[string]bool{}},
	}

	res := application.RecommendByPrompt(
		"Aku mau makan, tapi jangan yang berat, jangan pedas, jangan mahal, dan jangan jauh.",
		members,
		foods,
	)

	if len(res.Recommendations) == 0 {
		t.Fatalf("expected recommendations, got none")
	}
	for _, rec := range res.Recommendations {
		if rec.SpiceLevel > 0 {
			t.Fatalf("expected non-spicy food, got %s (spice=%d)", rec.FoodName, rec.SpiceLevel)
		}
		if rec.BudgetTier > 1 {
			t.Fatalf("expected budget tier 1, got %s (tier=%d)", rec.FoodName, rec.BudgetTier)
		}
	}
	if res.Recommendations[0].FoodID != "soto" {
		t.Fatalf("expected Soto Ayam top recommendation, got %s", res.Recommendations[0].FoodName)
	}
}
