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
	repo        domain.Repository
	hub         *RoomHub
	aiExtractor domain.AIConstraintExtractor
}

func NewService(repo domain.Repository, aiExtractor ...domain.AIConstraintExtractor) *Service {
	var ext domain.AIConstraintExtractor
	if len(aiExtractor) > 0 {
		ext = aiExtractor[0]
	}
	return &Service{
		repo:        repo,
		hub:         NewRoomHub(),
		aiExtractor: ext,
	}
}

func (s *Service) Hub() *RoomHub {
	return s.hub
}

func (s *Service) ActiveRoomID(ctx context.Context, userID string) (string, error) {
	roomCtx, err := s.repo.LoadActiveRoomContext(ctx, userID)
	if err != nil {
		return "", err
	}
	return roomCtx.RoomID, nil
}

type VoteResult struct {
	Matched    bool                    `json:"matched"`
	VotesCount int                     `json:"votesCount"`
	Needed     int                     `json:"needed"`
	Session    *domain.MatchingSession `json:"session"`
}

func (s *Service) CastCollaborativeVote(ctx context.Context, sessionID, foodID, userID string) (*VoteResult, error) {
	if strings.TrimSpace(sessionID) == "" || strings.TrimSpace(foodID) == "" {
		return nil, sharederr.ErrValidation
	}

	session, err := s.repo.GetSessionForMember(ctx, sessionID, userID)
	if err != nil {
		return nil, err
	}

	roomCtx, err := s.repo.LoadActiveRoomContext(ctx, userID)
	if err != nil {
		return nil, err
	}

	needed := len(roomCtx.Members)
	if needed < 1 {
		needed = 1
	}

	votes := s.hub.RecordVote(sessionID, foodID, userID)
	foodName := ""
	for _, r := range session.Results {
		if r.FoodID == foodID {
			foodName = r.FoodName
			break
		}
	}

	if votes >= needed {
		updated, err := s.repo.SelectFoodForMember(ctx, sessionID, foodID, userID)
		if err != nil {
			return nil, err
		}
		s.hub.Publish(RoomEvent{
			Type:      "match_found",
			RoomID:    session.RoomID,
			SessionID: session.ID,
			FoodID:    foodID,
			FoodName:  foodName,
			ActorID:   userID,
			Message:   "It's a Match! Kalian sepakat memilih " + foodName + "!",
		})
		return &VoteResult{
			Matched:    true,
			VotesCount: votes,
			Needed:     needed,
			Session:    updated,
		}, nil
	}

	s.hub.Publish(RoomEvent{
		Type:      "vote_cast",
		RoomID:    session.RoomID,
		SessionID: session.ID,
		FoodID:    foodID,
		FoodName:  foodName,
		ActorID:   userID,
		Message:   "Partner menyukai " + foodName + "! Giliranmu memilih.",
	})

	return &VoteResult{
		Matched:    false,
		VotesCount: votes,
		Needed:     needed,
		Session:    session,
	}, nil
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
