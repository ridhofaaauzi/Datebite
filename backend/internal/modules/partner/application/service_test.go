package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/datebite/backend/internal/modules/partner/application"
	"github.com/datebite/backend/internal/modules/partner/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type memPartnerRepo struct {
	rooms map[string]*domain.PartnerRoom
}

func newMemPartnerRepo() *memPartnerRepo {
	return &memPartnerRepo{rooms: map[string]*domain.PartnerRoom{}}
}

func (m *memPartnerRepo) CreateRoomWithOwner(_ context.Context, name, inviteCode, ownerUserID string) (*domain.PartnerRoom, error) {
	for _, r := range m.rooms {
		for _, mb := range r.Members {
			if mb.UserID == ownerUserID {
				return nil, sharederr.ErrConflict
			}
		}
	}
	room := &domain.PartnerRoom{
		ID:         "room-1",
		Name:       name,
		InviteCode: inviteCode,
		CreatedBy:  ownerUserID,
		Status:     "active",
		MaxMembers: domain.MaxMembersPerRoom,
		Members: []domain.Member{
			{UserID: ownerUserID, FullName: "User A", Role: "owner", JoinedAt: time.Now().UTC()},
		},
		CreatedAt: time.Now().UTC(),
	}
	m.rooms[room.ID] = room
	return room, nil
}

func (m *memPartnerRepo) JoinRoomByInviteCode(_ context.Context, inviteCode, userID string) (*domain.PartnerRoom, error) {
	for _, r := range m.rooms {
		if r.InviteCode == inviteCode {
			if len(r.Members) >= r.MaxMembers {
				return nil, sharederr.ErrRoomFull
			}
			r.Members = append(r.Members, domain.Member{
				UserID: userID, FullName: "User B", Role: "member", JoinedAt: time.Now().UTC(),
			})
			return r, nil
		}
	}
	return nil, sharederr.ErrNotFound
}

func (m *memPartnerRepo) FindActiveRoomByUserID(_ context.Context, userID string) (*domain.PartnerRoom, error) {
	for _, r := range m.rooms {
		for _, mb := range r.Members {
			if mb.UserID == userID {
				return r, nil
			}
		}
	}
	return nil, sharederr.ErrNotFound
}

func (m *memPartnerRepo) LeaveRoom(_ context.Context, roomID, userID string) error {
	r, ok := m.rooms[roomID]
	if !ok {
		return sharederr.ErrForbidden
	}
	filtered := make([]domain.Member, 0, len(r.Members))
	found := false
	for _, mb := range r.Members {
		if mb.UserID == userID {
			found = true
			continue
		}
		filtered = append(filtered, mb)
	}
	if !found {
		return sharederr.ErrForbidden
	}
	r.Members = filtered
	return nil
}

func TestPartnerRoomLifecycleAndLimit(t *testing.T) {
	ctx := context.Background()
	svc := application.NewService(newMemPartnerRepo())

	room, err := svc.CreateRoom(ctx, "user-a", "Makan Malam")
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	if !strings.HasPrefix(room.InviteCode, "DATE-") || len(room.InviteCode) != 9 {
		t.Fatalf("unexpected invite code format: %s", room.InviteCode)
	}

	// User B joins
	joined, err := svc.JoinRoom(ctx, "user-b", strings.ToLower(room.InviteCode))
	if err != nil {
		t.Fatalf("join room failed: %v", err)
	}
	if len(joined.Members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(joined.Members))
	}

	// User C rejected (BR-01, BR-10)
	if _, err := svc.JoinRoom(ctx, "user-c", room.InviteCode); !errors.Is(err, sharederr.ErrRoomFull) {
		t.Fatalf("expected ErrRoomFull, got %v", err)
	}

	// Non-member cannot leave (BR-09)
	if err := svc.LeaveRoom(ctx, room.ID, "user-c"); !errors.Is(err, sharederr.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}

	// User B leaves
	if err := svc.LeaveRoom(ctx, room.ID, "user-b"); err != nil {
		t.Fatalf("leave room failed: %v", err)
	}
}
