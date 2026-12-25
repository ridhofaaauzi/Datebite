package application

import (
	"context"
	"strings"

	"github.com/datebite/backend/internal/modules/wishlist/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID, scope string) ([]domain.WishlistItem, error) {
	switch scope {
	case "", "all":
		scope = "all"
	case "personal", "shared":
	default:
		return nil, sharederr.ErrValidation
	}
	return s.repo.List(ctx, userID, scope)
}

func (s *Service) Add(ctx context.Context, input domain.AddWishlistInput) (*domain.WishlistItem, error) {
	input.RestaurantID = strings.TrimSpace(input.RestaurantID)
	if input.RestaurantID == "" {
		return nil, sharederr.ErrValidation
	}
	return s.repo.Add(ctx, input)
}

func (s *Service) Delete(ctx context.Context, wishlistID, userID string) error {
	if strings.TrimSpace(wishlistID) == "" {
		return sharederr.ErrValidation
	}
	return s.repo.Delete(ctx, wishlistID, userID)
}
