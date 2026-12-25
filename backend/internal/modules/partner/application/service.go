package application

import (
	"context"
	"crypto/rand"
	"math/big"
	"strings"

	"github.com/datebite/backend/internal/modules/partner/domain"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

const inviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateRoom(ctx context.Context, userID, name string) (*domain.PartnerRoom, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		trimmedName = "Ruang Makan Bersama"
	}
	if len(trimmedName) > 80 {
		return nil, sharederr.ErrValidation
	}

	code, err := generateInviteCode()
	if err != nil {
		return nil, err
	}

	return s.repo.CreateRoomWithOwner(ctx, trimmedName, code, userID)
}

func (s *Service) JoinRoom(ctx context.Context, userID, inviteCode string) (*domain.PartnerRoom, error) {
	normalized := strings.ToUpper(strings.TrimSpace(inviteCode))
	if normalized == "" {
		return nil, sharederr.ErrValidation
	}
	return s.repo.JoinRoomByInviteCode(ctx, normalized, userID)
}

func (s *Service) GetCurrentRoom(ctx context.Context, userID string) (*domain.PartnerRoom, error) {
	return s.repo.FindActiveRoomByUserID(ctx, userID)
}

func (s *Service) LeaveRoom(ctx context.Context, roomID, userID string) error {
	if strings.TrimSpace(roomID) == "" {
		return sharederr.ErrValidation
	}
	return s.repo.LeaveRoom(ctx, roomID, userID)
}

func generateInviteCode() (string, error) {
	b := make([]byte, 4)
	max := big.NewInt(int64(len(inviteAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = inviteAlphabet[n.Int64()]
	}
	return "DATE-" + string(b), nil
}
