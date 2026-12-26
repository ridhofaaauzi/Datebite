package domain

import "strings"

var foodSynonymGroups = [][]string{
	{"kopi", "coffee", "cafe", "kafe", "coffeeshop", "coffee shop", "warkop", "ngopi", "espresso", "latte", "roastery"},
	{"bakso", "baso", "meatball"},
	{"mie", "mi", "bakmi", "bakmie", "noodle", "noodles"},
	{"sate", "satay"},
	{"ayam", "chicken", "geprek"},
	{"seblak", "pedas"},
	{"ramen", "udon", "japanese", "jepang"},
	{"sushi", "sashimi", "japanese", "jepang"},
	{"korea", "korean", "bbq", "grill"},
	{"seafood", "ikan", "udang", "cumi", "kepiting"},
	{"burger", "steak", "pasta", "western", "pizza"},
	{"padang", "rendang", "minang", "nasi"},
	{"soto", "sop", "soup", "berkuah"},
	{"dimsum", "dim sum", "dumpling"},
	{"martabak", "terang bulan"},
	{"dessert", "kue", "cake", "bakery", "gelato", "ice cream", "es krim", "manis", "pastry"},
}

// ExpandSearchTerms normalizes a food query, corrects common 1-char typos (e.g. "coffe", "caffe", "baso"),
// and expands it into relevant Indonesian/English synonyms.
func ExpandSearchTerms(rawQuery string) []string {
	cleaned := strings.ToLower(strings.TrimSpace(rawQuery))
	if cleaned == "" {
		return nil
	}

	seen := map[string]bool{cleaned: true}
	terms := []string{cleaned}

	words := strings.Fields(cleaned)
	for _, w := range words {
		if len(w) >= 3 && !seen[w] {
			seen[w] = true
			terms = append(terms, w)
		}
	}

	for _, group := range foodSynonymGroups {
		matchedGroup := false
		for _, syn := range group {
			if cleaned == syn || strings.Contains(cleaned, syn) {
				matchedGroup = true
				break
			}
			for _, w := range words {
				if w == syn || (len(w) >= 4 && len(syn) >= 4 && levenshteinAtMostOne(w, syn)) {
					matchedGroup = true
					break
				}
			}
			if matchedGroup {
				break
			}
		}
		if matchedGroup {
			for _, syn := range group {
				if !seen[syn] {
					seen[syn] = true
					terms = append(terms, syn)
				}
			}
		}
	}

	return terms
}

// MatchesFoodQuery returns true if a restaurant's name or tags strictly match the expanded query terms.
func MatchesFoodQuery(name string, tags []string, rawQuery string) bool {
	terms := ExpandSearchTerms(rawQuery)
	if len(terms) == 0 {
		return true
	}

	nameLower := strings.ToLower(name)
	nameWords := strings.Fields(nameLower)

	for _, term := range terms {
		if strings.Contains(nameLower, term) {
			return true
		}
		if len(term) >= 4 {
			for _, nw := range nameWords {
				if len(nw) >= 4 && levenshteinAtMostOne(nw, term) {
					return true
				}
			}
		}
		for _, tag := range tags {
			tagLower := strings.ToLower(strings.TrimSpace(tag))
			if tagLower == "" {
				continue
			}
			if strings.Contains(tagLower, term) {
				return true
			}
			if len(term) >= 4 && len(tagLower) >= 4 && levenshteinAtMostOne(tagLower, term) {
				return true
			}
		}
	}
	return false
}

// levenshteinAtMostOne checks if two ASCII/UTF-8 rune slices differ by at most 1 edit (insert, delete, or substitute).
func levenshteinAtMostOne(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la-lb > 1 || lb-la > 1 {
		return false
	}
	if la == lb {
		diffs := 0
		for i := range ra {
			if ra[i] != rb[i] {
				diffs++
				if diffs > 1 {
					return false
				}
			}
		}
		return true
	}
	// Ensure ra is the shorter slice
	if la > lb {
		ra, rb = rb, ra
		la, lb = lb, la
	}
	i, j, diffs := 0, 0, 0
	for i < la && j < lb {
		if ra[i] == rb[j] {
			i++
			j++
		} else {
			diffs++
			if diffs > 1 {
				return false
			}
			j++
		}
	}
	return true
}
