package application_test

import (
	"testing"

	"github.com/datebite/backend/internal/modules/matching/application"
	"github.com/datebite/backend/internal/modules/matching/domain"
)

func sampleFoods() []domain.FoodCandidate {
	return []domain.FoodCandidate{
		{ID: "bakso", CategoryID: "berkuah", CategoryName: "Berkuah", Name: "Bakso", SpiceLevel: 1, BudgetTier: 1},
		{ID: "mie-ayam", CategoryID: "nasi-mie", CategoryName: "Nasi & Mie", Name: "Mie Ayam", SpiceLevel: 0, BudgetTier: 1},
		{ID: "seblak", CategoryID: "berkuah", CategoryName: "Berkuah", Name: "Seblak", SpiceLevel: 3, BudgetTier: 1},
		{ID: "sushi", CategoryID: "jp", CategoryName: "Jepang", Name: "Sushi", SpiceLevel: 0, BudgetTier: 3},
		{ID: "seafood", CategoryID: "sea", CategoryName: "Seafood", Name: "Seafood Bakar", SpiceLevel: 1, BudgetTier: 3},
	}
}

func TestRankFoodCandidates_MutualLikesAndHardExclude(t *testing.T) {
	// PRD Section 4.3 scenario:
	// User A likes Bakso, Seblak, Mie Ayam; dislikes Sushi
	// User B likes Bakso, Mie Ayam; dislikes Seafood & Seblak
	members := []domain.MemberPreferenceSnapshot{
		{
			UserID:         "a",
			SpiceTolerance: 3,
			Likes:          map[string]bool{"bakso": true, "seblak": true, "mie-ayam": true},
			Dislikes:       map[string]bool{"sushi": true},
		},
		{
			UserID:         "b",
			SpiceTolerance: 1,
			Likes:          map[string]bool{"bakso": true, "mie-ayam": true},
			Dislikes:       map[string]bool{"seafood": true, "seblak": true},
		},
	}

	results, usedFallback, _ := application.RankFoodCandidates(members, sampleFoods(), nil, nil)
	if usedFallback {
		t.Fatalf("expected mutual match, got fallback")
	}
	if len(results) != 2 {
		t.Fatalf("expected exactly 2 safe foods (Bakso, Mie Ayam), got %d", len(results))
	}
	for _, r := range results {
		if r.FoodID == "sushi" || r.FoodID == "seafood" || r.FoodID == "seblak" {
			t.Fatalf("BR-03 violated: disliked food %s appeared in results", r.FoodID)
		}
		if !r.MatchedBoth {
			t.Fatalf("expected matchedBoth=true for %s", r.FoodID)
		}
	}
}

func TestRankFoodCandidates_FallbackWhenNoMutualLikes(t *testing.T) {
	members := []domain.MemberPreferenceSnapshot{
		{
			UserID:         "a",
			SpiceTolerance: 2,
			Likes:          map[string]bool{"bakso": true},
			Dislikes:       map[string]bool{"sushi": true},
		},
		{
			UserID:         "b",
			SpiceTolerance: 1,
			Likes:          map[string]bool{"mie-ayam": true},
			Dislikes:       map[string]bool{"seblak": true},
		},
	}

	budget := 1
	results, usedFallback, _ := application.RankFoodCandidates(members, sampleFoods(), &budget, nil)
	if !usedFallback {
		t.Fatalf("expected fallback when no mutual likes exist")
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 safe budget-1 alternatives, got %d", len(results))
	}
	for _, r := range results {
		if r.FoodID == "seblak" || r.FoodID == "sushi" {
			t.Fatalf("BR-03 violated in fallback: %s", r.FoodID)
		}
		if !r.IsFallback {
			t.Fatalf("expected IsFallback=true")
		}
	}
}

func TestPickTerserah_ExcludesDislikedAndSupportsSpinAgain(t *testing.T) {
	members := []domain.MemberPreferenceSnapshot{
		{UserID: "a", SpiceTolerance: 2, Dislikes: map[string]bool{"sushi": true, "seafood": true}},
		{UserID: "b", SpiceTolerance: 2, Dislikes: map[string]bool{"seblak": true}},
	}

	// Only bakso and mie-ayam remain. Exclude bakso to simulate Spin Ulang (TRS-06).
	picked, _ := application.PickTerserah(members, sampleFoods(), nil, nil, []string{"bakso"})
	if len(picked) != 1 || picked[0].FoodID != "mie-ayam" {
		t.Fatalf("expected mie-ayam after excluding bakso, got %+v", picked)
	}
}
