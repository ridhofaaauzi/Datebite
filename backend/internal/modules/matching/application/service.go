package application

import (
	"context"
	"strings"

	"github.com/datebite/backend/internal/modules/matching/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type StartMatchingInput struct {
	BudgetTier *int
	CategoryID *string
}

type TerserahInput struct {
	BudgetTier     *int
	CategoryID     *string
	ExcludeFoodIDs []string
}

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) StartMatching(ctx context.Context, userID string, input StartMatchingInput) (*domain.MatchingSession, error) {
	if err := validateFilters(input.BudgetTier); err != nil {
		return nil, err
	}

	roomCtx, err := s.repo.LoadActiveRoomContext(ctx, userID)
	if err != nil {
		return nil, err
	}

	results, _, message := RankFoodCandidates(roomCtx.Members, roomCtx.Foods, input.BudgetTier, input.CategoryID)

	session := &domain.MatchingSession{
		RoomID:      roomCtx.RoomID,
		InitiatedBy: userID,
		Mode:        "matching",
		BudgetTier:  input.BudgetTier,
		CategoryID:  normalizeOptionalID(input.CategoryID),
		Status:      "in_progress",
		Message:     message,
		Results:     results,
	}

	if err := s.repo.CreateSessionWithResults(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *Service) GetSession(ctx context.Context, sessionID, userID string) (*domain.MatchingSession, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, sharederr.ErrValidation
	}
	return s.repo.GetSessionForMember(ctx, sessionID, userID)
}

func (s *Service) SelectFood(ctx context.Context, sessionID, foodID, userID string) (*domain.MatchingSession, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(foodID) == "" {
		return nil, sharederr.ErrValidation
	}
	return s.repo.SelectFoodForMember(ctx, sessionID, foodID, userID)
}

func (s *Service) RunTerserah(ctx context.Context, userID string, input TerserahInput) (*domain.TerserahResponse, error) {
	if err := validateFilters(input.BudgetTier); err != nil {
		return nil, err
	}

	roomCtx, err := s.repo.LoadActiveRoomContext(ctx, userID)
	if err != nil {
		return nil, err
	}

	picked, message := PickTerserah(roomCtx.Members, roomCtx.Foods, input.BudgetTier, input.CategoryID, input.ExcludeFoodIDs)

	session := &domain.MatchingSession{
		RoomID:      roomCtx.RoomID,
		InitiatedBy: userID,
		Mode:        "terserah",
		BudgetTier:  input.BudgetTier,
		CategoryID:  normalizeOptionalID(input.CategoryID),
		Status:      "completed",
		Message:     message,
		Results:     picked,
	}
	if len(picked) > 0 {
		primaryID := picked[0].FoodID
		session.SelectedFoodID = &primaryID
		picked[0].IsSelected = true
	}

	if err := s.repo.CreateSessionWithResults(ctx, session); err != nil {
		return nil, err
	}

	resp := &domain.TerserahResponse{
		SessionID:    session.ID,
		Alternatives: []domain.MatchingResultItem{},
		Message:      message,
	}
	if len(picked) > 0 {
		primary := picked[0]
		resp.Primary = &primary
		if len(picked) > 1 {
			resp.Alternatives = picked[1:]
		}
	}
	return resp, nil
}

func validateFilters(budgetTier *int) error {
	if budgetTier != nil && (*budgetTier < 1 || *budgetTier > 4) {
		return sharederr.ErrValidation
	}
	return nil
}

func normalizeOptionalID(id *string) *string {
	if id == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*id)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
