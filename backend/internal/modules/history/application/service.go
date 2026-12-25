package application

import (
	"context"

	"github.com/datebite/backend/internal/modules/history/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetOverview(ctx context.Context, userID string) (*domain.HistoryOverview, error) {
	return s.repo.GetOverviewForUser(ctx, userID)
}

func (s *Service) RecordVisit(ctx context.Context, input domain.RecordVisitInput) (*domain.VisitHistory, error) {
	if (input.RestaurantID == nil || *input.RestaurantID == "") && (input.FoodID == nil || *input.FoodID == "") {
		return nil, sharederr.ErrValidation
	}
	return s.repo.RecordVisit(ctx, input)
}
