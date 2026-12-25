package application

import (
	"math/rand/v2"
	"sort"

	"github.com/datebite/backend/internal/modules/matching/domain"
)

// RankFoodCandidates applies DateBite MVP rule-based matching:
// 1. Hard-excludes any food disliked by ANY member (BR-03).
// 2. Applies optional budgetTier (<=) and categoryId filters (BR-04).
// 3. Prioritizes foods liked by all members; falls back to non-disliked foods if no mutual likes exist (BR-05).
// 4. Scores using mutual likes, safe spice level MIN(members), and budget fit.
func RankFoodCandidates(
	members []domain.MemberPreferenceSnapshot,
	foods []domain.FoodCandidate,
	budgetTier *int,
	categoryID *string,
) (results []domain.MatchingResultItem, usedFallback bool, message string) {
	disliked := make(map[string]bool)
	maxSafeSpice := 3
	for _, m := range members {
		if m.SpiceTolerance < maxSafeSpice {
			maxSafeSpice = m.SpiceTolerance
		}
		for fid := range m.Dislikes {
			disliked[fid] = true
		}
	}

	memberCount := len(members)
	var mutualLikes []domain.MatchingResultItem
	var partialOrNeutral []domain.MatchingResultItem

	for _, f := range foods {
		// BR-03: Hard exclude any food disliked by either user
		if disliked[f.ID] {
			continue
		}
		if budgetTier != nil && f.BudgetTier > *budgetTier {
			continue
		}
		if categoryID != nil && *categoryID != "" && f.CategoryID != *categoryID {
			continue
		}

		likeCount := 0
		for _, m := range members {
			if m.Likes[f.ID] {
				likeCount++
			}
		}

		score := 10.0
		matchedBoth := memberCount > 0 && likeCount == memberCount
		if matchedBoth {
			score += 100.0
		} else if likeCount > 0 {
			score += 40.0 * float64(likeCount)
		}

		if f.SpiceLevel <= maxSafeSpice {
			score += 20.0
		} else {
			score -= float64((f.SpiceLevel - maxSafeSpice) * 10)
		}

		if budgetTier != nil && f.BudgetTier == *budgetTier {
			score += 10.0
		}

		item := domain.MatchingResultItem{
			FoodID:            f.ID,
			FoodName:          f.Name,
			CategoryName:      f.CategoryName,
			Description:       f.Description,
			SpiceLevel:        f.SpiceLevel,
			BudgetTier:        f.BudgetTier,
			EstimatedMinPrice: f.EstimatedMinPrice,
			EstimatedMaxPrice: f.EstimatedMaxPrice,
			Score:             score,
			MatchedBoth:       matchedBoth,
		}

		if matchedBoth {
			mutualLikes = append(mutualLikes, item)
		} else {
			partialOrNeutral = append(partialOrNeutral, item)
		}
	}

	sortByScore := func(items []domain.MatchingResultItem) {
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Score != items[j].Score {
				return items[i].Score > items[j].Score
			}
			return items[i].FoodName < items[j].FoodName
		})
	}

	if len(mutualLikes) > 0 {
		sortByScore(mutualLikes)
		sortByScore(partialOrNeutral)
		combined := append(mutualLikes, partialOrNeutral...)
		if len(combined) > 10 {
			combined = combined[:10]
		}
		for i := range combined {
			combined[i].Rank = i + 1
		}
		return combined, false, "Ditemukan makanan yang cocok untuk selera kalian berdua!"
	}

	if len(partialOrNeutral) > 0 {
		sortByScore(partialOrNeutral)
		if len(partialOrNeutral) > 10 {
			partialOrNeutral = partialOrNeutral[:10]
		}
		for i := range partialOrNeutral {
			partialOrNeutral[i].Rank = i + 1
			partialOrNeutral[i].IsFallback = true
		}
		return partialOrNeutral, true, "Belum ada makanan yang disukai keduanya secara langsung, berikut alternatif aman tanpa pantangan."
	}

	return nil, true, "Belum ditemukan pilihan yang memenuhi seluruh filter dan pantangan. Coba longgarkan budget atau kategori."
}

// PickTerserah randomly selects 1 primary recommendation and up to 3 alternatives
// from non-disliked candidates matching filters (BR-03, BR-06, TRS-06, TRS-07).
func PickTerserah(
	members []domain.MemberPreferenceSnapshot,
	foods []domain.FoodCandidate,
	budgetTier *int,
	categoryID *string,
	excludeFoodIDs []string,
) (picked []domain.MatchingResultItem, message string) {
	ranked, usedFallback, msg := RankFoodCandidates(members, foods, budgetTier, categoryID)
	if len(ranked) == 0 {
		return nil, msg
	}

	excluded := make(map[string]bool, len(excludeFoodIDs))
	for _, id := range excludeFoodIDs {
		excluded[id] = true
	}

	pool := make([]domain.MatchingResultItem, 0, len(ranked))
	for _, item := range ranked {
		if !excluded[item.FoodID] {
			pool = append(pool, item)
		}
	}
	// If spin-again excluded all available items, reset pool so user still gets a valid pick
	if len(pool) == 0 {
		pool = append(pool, ranked...)
	}

	// Weighted shuffle: pick primary from top candidates, then alternatives
	rand.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	limit := 4
	if len(pool) < limit {
		limit = len(pool)
	}
	selected := pool[:limit]
	for i := range selected {
		selected[i].Rank = i + 1
		selected[i].IsFallback = usedFallback
	}

	if usedFallback {
		return selected, "Terserah Mode memilihkan opsi aman tanpa pantangan untuk kalian!"
	}
	return selected, "Terserah Mode sudah memilihkan makanan untuk kalian!"
}
