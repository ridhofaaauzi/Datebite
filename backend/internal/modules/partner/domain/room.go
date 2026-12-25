package domain

import (
	"context"
	"time"
)

const MaxMembersPerRoom = 2

type Member struct {
	UserID   string    `json:"userId"`
	FullName string    `json:"fullName"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joinedAt"`
}

type PartnerRoom struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	InviteCode string    `json:"inviteCode"`
	CreatedBy  string    `json:"createdBy"`
	Status     string    `json:"status"`
	MaxMembers int       `json:"maxMembers"`
	Members    []Member  `json:"members"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Repository interface {
	CreateRoomWithOwner(ctx context.Context, name, inviteCode, ownerUserID string) (*PartnerRoom, error)
	JoinRoomByInviteCode(ctx context.Context, inviteCode, userID string) (*PartnerRoom, error)
	FindActiveRoomByUserID(ctx context.Context, userID string) (*PartnerRoom, error)
	LeaveRoom(ctx context.Context, roomID, userID string) error
}
