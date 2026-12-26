package domain_test

import (
	"testing"

	"github.com/datebite/backend/internal/modules/restaurant/domain"
)

func TestMatchesFoodQuery_CoffeeAndCafeTypos(t *testing.T) {
	cases := []struct {
		query   string
		name    string
		tags    []string
		matches bool
	}{
		{"coffe", "Kopi Kalyan & Dessert Wijaya", []string{"kopi", "dessert"}, true},
		{"caffe", "Kopi Kalyan & Dessert Wijaya", []string{"kopi", "dessert"}, true},
		{"coffe", "Starbucks Coffee Senayan", []string{"cafe"}, true},
		{"caffe", "Kedai Kopi Tuku", []string{"coffee"}, true},
		{"coffe", "Bakso Boedjangan Kemang", []string{"bakso", "mie ayam", "berkuah"}, false},
		{"caffe", "Sate Khas Senayan", []string{"sate ayam", "soto ayam"}, false},
		{"baso", "Bakso Boedjangan Kemang", []string{"bakso"}, true},
		{"baso", "Sushi Tei Plaza Indonesia", []string{"sushi", "ramen"}, false},
	}

	for _, tc := range cases {
		got := domain.MatchesFoodQuery(tc.name, tc.tags, tc.query)
		if got != tc.matches {
			t.Errorf("MatchesFoodQuery(%q, %v, %q) = %v, want %v", tc.name, tc.tags, tc.query, got, tc.matches)
		}
	}
}
