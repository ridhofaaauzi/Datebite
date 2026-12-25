package domain

import (
	"context"
	"time"
)

type WishlistItem struct {
	ID              string    `json:"id"`
	UserID          string    `json:"userId"`
	AddedByName     string    `json:"addedByName"`
	RoomID          *string   `json:"roomId,omitempty"`
	IsShared        bool      `json:"isShared"`
	RestaurantID    string    `json:"restaurantId"`
	RestaurantName  string    `json:"restaurantName"`
	Address         string    `json:"address"`
	PriceRangeLabel *string   `json:"priceRangeLabel,omitempty"`
	Rating          *float64  `json:"rating,omitempty"`
	GoogleMapsURL   string    `json:"googleMapsUrl"`
	Notes           *string   `json:"notes,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}

type AddWishlistInput struct {
	UserID       string
	RestaurantID string
	Shared       bool
	Notes        *string
}

type Repository interface {
	List(ctx context.Context, userID, scope string) ([]WishlistItem, error)
	Add(ctx context.Context, input AddWishlistInput) (*WishlistItem, error)
	Delete(ctx context.Context, wishlistID, userID string) error
}
