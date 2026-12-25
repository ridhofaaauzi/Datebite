package domain

import (
	"context"
	"time"
)

type VisitHistory struct {
	ID             string    `json:"id"`
	RoomID         string    `json:"roomId"`
	RestaurantID   *string   `json:"restaurantId,omitempty"`
	RestaurantName *string   `json:"restaurantName,omitempty"`
	Address        *string   `json:"address,omitempty"`
	FoodID         *string   `json:"foodId,omitempty"`
	FoodName       *string   `json:"foodName,omitempty"`
	Notes          *string   `json:"notes,omitempty"`
	VisitedAt      time.Time `json:"visitedAt"`
}

type SessionHistory struct {
	ID               string    `json:"id"`
	Mode             string    `json:"mode"`
	Status           string    `json:"status"`
	SelectedFoodName *string   `json:"selectedFoodName,omitempty"`
	CategoryName     *string   `json:"categoryName,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
}

type CategoryStat struct {
	CategoryName string `json:"categoryName"`
	Count        int    `json:"count"`
}

type HistoryOverview struct {
	Visits        []VisitHistory   `json:"visits"`
	Sessions      []SessionHistory `json:"sessions"`
	TopCategories []CategoryStat   `json:"topCategories"`
}

type RecordVisitInput struct {
	UserID       string
	RestaurantID *string
	FoodID       *string
	SessionID    *string
	Notes        *string
}

type Repository interface {
	GetOverviewForUser(ctx context.Context, userID string) (*HistoryOverview, error)
	RecordVisit(ctx context.Context, input RecordVisitInput) (*VisitHistory, error)
}
