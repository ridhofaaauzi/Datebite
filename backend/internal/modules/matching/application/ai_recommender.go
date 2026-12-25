package application

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/datebite/backend/internal/modules/matching/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type AIRecommendResponse struct {
	Prompt                 string                      `json:"prompt"`
	AIEngine               string                      `json:"aiEngine"`
	InterpretedConstraints []string                    `json:"interpretedConstraints"`
	Summary                string                      `json:"summary"`
	Recommendations        []domain.MatchingResultItem `json:"recommendations"`
}

type parsedConstraints struct {
	maxSpice         *int
	preferSpicy      bool
	maxBudgetTier    *int
	preferLight      bool
	preferHeavy      bool
	boostCategories  map[string]bool
	excludedKeywords []string
	labels           []string
}

func parseNaturalPrompt(prompt string) parsedConstraints {
	lower := strings.ToLower(strings.TrimSpace(prompt))
	pc := parsedConstraints{
		boostCategories: map[string]bool{},
	}

	// Spice detection
	if containsAny(lower, "jangan pedas", "tidak pedas", "nggak pedas", "gak pedas", "ga pedas", "anti pedas", "tanpa pedas", "no spicy") {
		zero := 0
		pc.maxSpice = &zero
		pc.labels = append(pc.labels, "Tidak pedas")
	} else if containsAny(lower, "pedas sedang", "agak pedas", "sedikit pedas") {
		one := 1
		pc.maxSpice = &one
		pc.labels = append(pc.labels, "Pedas ringan")
	} else if containsAny(lower, "suka pedas", "pengen pedas", "mau pedas", "yang pedas") {
		pc.preferSpicy = true
		pc.labels = append(pc.labels, "Suka pedas")
	}

	// Budget detection
	if containsAny(lower, "jangan mahal", "tidak mahal", "nggak mahal", "gak mahal", "murah", "hemat", "di bawah 50", "< 50", "budget rendah") {
		t := 1
		pc.maxBudgetTier = &t
		pc.labels = append(pc.labels, "Hemat (< Rp50rb)")
	} else if containsAny(lower, "di bawah 100", "< 100", "sedang", "standar", "menengah") {
		t := 2
		pc.maxBudgetTier = &t
		pc.labels = append(pc.labels, "Budget <= Rp100rb")
	} else if containsAny(lower, "mewah", "fancy", "spesial", "anniversary") {
		pc.boostCategories["western"] = true
		pc.boostCategories["japanese-korean"] = true
		pc.labels = append(pc.labels, "Suasana spesial")
	}

	// Heaviness / Meal style
	if containsAny(lower, "jangan berat", "tidak berat", "nggak berat", "gak berat", "ringan", "cemilan", "ngemil", "snack", "manis", "dessert", "kopi") {
		pc.preferLight = true
		pc.boostCategories["cemilan-dessert"] = true
		pc.labels = append(pc.labels, "Makanan ringan / santai")
	} else if containsAny(lower, "kenyang", "lapar banget", "makan berat", "pakai nasi") {
		pc.preferHeavy = true
		pc.boostCategories["nasi-mie"] = true
		pc.boostCategories["bakar-goreng"] = true
		pc.labels = append(pc.labels, "Makanan mengenyangkan")
	}

	// Weather & craving hints (PRD Section 15.2)
	if containsAny(lower, "hujan", "dingin", "hangat", "berkuah", "kuah", "seger", "segar") {
		pc.boostCategories["berkuah"] = true
		pc.labels = append(pc.labels, "Hangat & berkuah")
	}
	if containsAny(lower, "jepang", "korea", "sushi", "ramen", "bbq") {
		pc.boostCategories["japanese-korean"] = true
		pc.labels = append(pc.labels, "Jepang / Korea")
	}
	if containsAny(lower, "seafood", "ikan", "udang", "cumi") && !containsAny(lower, "jangan seafood", "tanpa seafood", "anti seafood") {
		pc.boostCategories["seafood"] = true
		pc.labels = append(pc.labels, "Seafood")
	}
	if containsAny(lower, "western", "burger", "steak", "pasta") {
		pc.boostCategories["western"] = true
		pc.labels = append(pc.labels, "Western")
	}

	// Negative food exclusions
	negPrefixes := []string{"jangan ", "tanpa ", "anti ", "gak mau ", "nggak mau ", "tidak mau "}
	knownKeywords := []string{"sushi", "seafood", "seblak", "bakso", "mie", "sate", "ramen", "burger", "steak", "padang", "geprek", "martabak", "dimsum"}
	for _, kw := range knownKeywords {
		for _, pref := range negPrefixes {
			if strings.Contains(lower, pref+kw) {
				pc.excludedKeywords = append(pc.excludedKeywords, kw)
				pc.labels = append(pc.labels, "Hindari "+kw)
				break
			}
		}
	}

	if len(pc.labels) == 0 {
		pc.labels = append(pc.labels, "Sesuai preferensi ruang")
	}
	return pc
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// RecommendByPrompt parses natural language preferences and ranks safe foods (PRD Section 15.1).
func RecommendByPrompt(
	prompt string,
	members []domain.MemberPreferenceSnapshot,
	foods []domain.FoodCandidate,
) AIRecommendResponse {
	pc := parseNaturalPrompt(prompt)
	return rankWithConstraints(prompt, "local", pc, members, foods)
}

func rankWithConstraints(
	prompt string,
	engine string,
	pc parsedConstraints,
	members []domain.MemberPreferenceSnapshot,
	foods []domain.FoodCandidate,
) AIRecommendResponse {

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
	if pc.maxSpice != nil && *pc.maxSpice < maxSafeSpice {
		maxSafeSpice = *pc.maxSpice
	}

	candidates := make([]domain.MatchingResultItem, 0)
	for _, f := range foods {
		if disliked[f.ID] {
			continue
		}
		nameLower := strings.ToLower(f.Name)
		excludedByPrompt := false
		for _, kw := range pc.excludedKeywords {
			if strings.Contains(nameLower, kw) || strings.Contains(strings.ToLower(f.CategoryName), kw) {
				excludedByPrompt = true
				break
			}
		}
		if excludedByPrompt {
			continue
		}

		if pc.maxSpice != nil && f.SpiceLevel > *pc.maxSpice {
			continue
		}
		if pc.maxBudgetTier != nil && f.BudgetTier > *pc.maxBudgetTier {
			continue
		}

		score := 20.0
		likeCount := 0
		for _, m := range members {
			if m.Likes[f.ID] {
				likeCount++
			}
		}
		matchedBoth := len(members) > 0 && likeCount == len(members)
		if matchedBoth {
			score += 50.0
		} else if likeCount > 0 {
			score += 20.0
		}

		if f.SpiceLevel <= maxSafeSpice {
			score += 15.0
		}
		if pc.preferSpicy && f.SpiceLevel >= 2 {
			score += 25.0
		}

		catLower := strings.ToLower(f.CategoryName)
		for slug := range pc.boostCategories {
			if strings.Contains(catLower, strings.Split(slug, "-")[0]) {
				score += 30.0
			}
		}
		if pc.preferLight && (strings.Contains(catLower, "cemilan") || strings.Contains(catLower, "kuah") || strings.Contains(nameLower, "dimsum") || strings.Contains(nameLower, "soto") || strings.Contains(nameLower, "mie")) {
			score += 25.0
		}
		if pc.preferHeavy && (strings.Contains(catLower, "nasi") || strings.Contains(catLower, "bakar") || strings.Contains(nameLower, "steak")) {
			score += 25.0
		}

		candidates = append(candidates, domain.MatchingResultItem{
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
		})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		return candidates[i].FoodName < candidates[j].FoodName
	})

	if len(candidates) > 4 {
		candidates = candidates[:4]
	}
	for i := range candidates {
		candidates[i].Rank = i + 1
	}

	summary := "Belum ada makanan yang cocok dengan seluruh batasanmu. Coba longgarkan salah satu syarat (misalnya budget atau level pedas)."
	if len(candidates) > 0 {
		summary = fmt.Sprintf(
			"Berdasarkan kebutuhanmu (%s), DateBite AI merekomendasikan %s sebagai pilihan paling pas!",
			strings.Join(pc.labels, ", "),
			candidates[0].FoodName,
		)
	}

	return AIRecommendResponse{
		Prompt:                 prompt,
		AIEngine:               engine,
		InterpretedConstraints: pc.labels,
		Summary:                summary,
		Recommendations:        candidates,
	}
}

func (s *Service) RecommendByAI(ctx context.Context, userID, prompt string) (*AIRecommendResponse, error) {
	trimmed := strings.TrimSpace(prompt)
	if len(trimmed) < 3 {
		return nil, sharederr.ErrValidation
	}

	roomCtx, err := s.repo.LoadActiveRoomContext(ctx, userID)
	if err != nil {
		return nil, err
	}

	if s.aiExtractor != nil {
		if extracted, extErr := s.aiExtractor.ExtractConstraints(ctx, trimmed); extErr == nil && extracted != nil {
			pc := parsedConstraints{
				maxSpice:         extracted.MaxSpice,
				preferSpicy:      extracted.PreferSpicy,
				maxBudgetTier:    extracted.MaxBudgetTier,
				preferLight:      extracted.PreferLight,
				preferHeavy:      extracted.PreferHeavy,
				boostCategories:  map[string]bool{},
				excludedKeywords: extracted.ExcludedKeywords,
				labels:           extracted.Labels,
			}
			for _, slug := range extracted.BoostCategories {
				pc.boostCategories[strings.ToLower(strings.TrimSpace(slug))] = true
			}
			if len(pc.labels) == 0 {
				pc.labels = []string{"Dianalisis Gemini AI"}
			}
			res := rankWithConstraints(trimmed, "gemini", pc, roomCtx.Members, roomCtx.Foods)
			return &res, nil
		}
	}

	res := RecommendByPrompt(trimmed, roomCtx.Members, roomCtx.Foods)
	return &res, nil
}
