package domain

import (
	"context"
	"time"
)

type FoodCandidate struct {
	ID                string
	CategoryID        string
	CategoryName      string
	Slug              string
	Name              string
	Description       *string
	SpiceLevel        int
	BudgetTier        int
	EstimatedMinPrice int
	EstimatedMaxPrice int
}

type MemberPreferenceSnapshot struct {
	UserID         string
	FullName       string
	SpiceTolerance int
	Likes          map[string]bool
	Dislikes       map[string]bool
}

type RoomMatchingContext struct {
	RoomID  string
	Members []MemberPreferenceSnapshot
	Foods   []FoodCandidate
}

type MatchingResultItem struct {
	FoodID            string  `json:"foodId"`
	FoodName          string  `json:"foodName"`
	CategoryName      string  `json:"categoryName"`
	Description       *string `json:"description,omitempty"`
	SpiceLevel        int     `json:"spiceLevel"`
	BudgetTier        int     `json:"budgetTier"`
	EstimatedMinPrice int     `json:"estimatedMinPrice"`
	EstimatedMaxPrice int     `json:"estimatedMaxPrice"`
	Score             float64 `json:"score"`
	Rank              int     `json:"rank"`
	MatchedBoth       bool    `json:"matchedBoth"`
	IsFallback        bool    `json:"isFallback"`
	IsSelected        bool    `json:"isSelected"`
}

type MatchingSession struct {
	ID             string               `json:"id"`
	RoomID         string               `json:"roomId"`
	InitiatedBy    string               `json:"initiatedBy"`
	Mode           string               `json:"mode"`
	BudgetTier     *int                 `json:"budgetTier,omitempty"`
	CategoryID     *string              `json:"categoryId,omitempty"`
	Status         string               `json:"status"`
	SelectedFoodID *string              `json:"selectedFoodId,omitempty"`
	Message        string               `json:"message,omitempty"`
	Results        []MatchingResultItem `json:"results"`
	CreatedAt      time.Time            `json:"createdAt"`
}

type TerserahResponse struct {
	SessionID    string               `json:"sessionId"`
	Primary      *MatchingResultItem  `json:"primary"`
	Alternatives []MatchingResultItem `json:"alternatives"`
	Message      string               `json:"message"`
}

type AIConstraints struct {
	MaxSpice         *int     `json:"maxSpice"`
	PreferSpicy      bool     `json:"preferSpicy"`
	MaxBudgetTier    *int     `json:"maxBudgetTier"`
	PreferLight      bool     `json:"preferLight"`
	PreferHeavy      bool     `json:"preferHeavy"`
	BoostCategories  []string `json:"boostCategories"`
	ExcludedKeywords []string `json:"excludedKeywords"`
	Labels           []string `json:"labels"`
}

type AIConstraintExtractor interface {
	ExtractConstraints(ctx context.Context, prompt string) (*AIConstraints, error)
}

type Repository interface {
	LoadActiveRoomContext(ctx context.Context, userID string) (*RoomMatchingContext, error)
	CreateSessionWithResults(ctx context.Context, session *MatchingSession) error
	GetSessionForMember(ctx context.Context, sessionID, userID string) (*MatchingSession, error)
	SelectFoodForMember(ctx context.Context, sessionID, foodID, userID string) (*MatchingSession, error)
}
