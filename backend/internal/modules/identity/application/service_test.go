package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/datebite/backend/internal/modules/identity/application"
	"github.com/datebite/backend/internal/modules/identity/domain"
	"github.com/datebite/backend/internal/modules/identity/infrastructure"
	"github.com/datebite/backend/internal/platform/clock"
	sharederr "github.com/datebite/backend/internal/shared/errors"
)

type memUserRepo struct {
	byEmail map[string]*domain.User
	byID    map[string]*domain.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		byEmail: map[string]*domain.User{},
		byID:    map[string]*domain.User{},
	}
}

func (m *memUserRepo) Create(_ context.Context, u *domain.User) error {
	if _, exists := m.byEmail[u.Email]; exists {
		return sharederr.ErrConflict
	}
	u.ID = "user-1"
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt
	cp := *u
	m.byEmail[u.Email] = &cp
	m.byID[u.ID] = &cp
	return nil
}

func (m *memUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, sharederr.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *memUserRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, sharederr.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *memUserRepo) UpdateProfile(_ context.Context, id, fullName string, avatarURL *string, spice int) (*domain.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, sharederr.ErrNotFound
	}
	u.FullName = fullName
	u.AvatarURL = avatarURL
	u.SpiceTolerance = spice
	cp := *u
	return &cp, nil
}

func (m *memUserRepo) UpdatePassword(_ context.Context, id, passwordHash string) error {
	u, ok := m.byID[id]
	if !ok {
		return sharederr.ErrNotFound
	}
	u.PasswordHash = passwordHash
	return nil
}

type memTokenRepo struct {
	tokens map[string]*domain.RefreshToken
}

func newMemTokenRepo() *memTokenRepo {
	return &memTokenRepo{tokens: map[string]*domain.RefreshToken{}}
}

func (m *memTokenRepo) Create(_ context.Context, rt *domain.RefreshToken) error {
	cp := *rt
	m.tokens[rt.TokenHash] = &cp
	return nil
}

func (m *memTokenRepo) FindActiveByHash(_ context.Context, hash string, now time.Time) (*domain.RefreshToken, error) {
	rt, ok := m.tokens[hash]
	if !ok || rt.RevokedAt != nil || !rt.ExpiresAt.After(now) {
		return nil, sharederr.ErrUnauthorized
	}
	cp := *rt
	return &cp, nil
}

func (m *memTokenRepo) RevokeByHash(_ context.Context, hash string, revokedAt time.Time) error {
	if rt, ok := m.tokens[hash]; ok {
		t := revokedAt
		rt.RevokedAt = &t
	}
	return nil
}

func (m *memTokenRepo) RevokeAllForUser(_ context.Context, userID string, revokedAt time.Time) error {
	for _, rt := range m.tokens {
		if rt.UserID == userID && rt.RevokedAt == nil {
			t := revokedAt
			rt.RevokedAt = &t
		}
	}
	return nil
}

type memResetRepo struct {
	byHash map[string]*domain.PasswordResetToken
	byID   map[string]*domain.PasswordResetToken
}

func newMemResetRepo() *memResetRepo {
	return &memResetRepo{
		byHash: map[string]*domain.PasswordResetToken{},
		byID:   map[string]*domain.PasswordResetToken{},
	}
}

func (m *memResetRepo) Create(_ context.Context, token *domain.PasswordResetToken) error {
	token.ID = "reset-1"
	cp := *token
	m.byHash[token.TokenHash] = &cp
	m.byID[token.ID] = &cp
	return nil
}

func (m *memResetRepo) FindActiveByHash(_ context.Context, tokenHash string, now time.Time) (*domain.PasswordResetToken, error) {
	rt, ok := m.byHash[tokenHash]
	if !ok || rt.UsedAt != nil || !rt.ExpiresAt.After(now) {
		return nil, sharederr.ErrUnauthorized
	}
	cp := *rt
	return &cp, nil
}

func (m *memResetRepo) MarkUsed(_ context.Context, id string, usedAt time.Time) error {
	if rt, ok := m.byID[id]; ok {
		t := usedAt
		rt.UsedAt = &t
	}
	return nil
}

func TestIdentityRegisterLoginRefreshLogout(t *testing.T) {
	ctx := context.Background()
	clk := clock.NewSystemClock()
	jwtMgr := infrastructure.NewJWTTokenManager("test-secret-key", 15*time.Minute, clk)
	svc := application.NewService(
		newMemUserRepo(),
		newMemTokenRepo(),
		infrastructure.NewBcryptHasher(),
		jwtMgr,
		clk,
		24*time.Hour,
	)

	// Register
	regRes, err := svc.Register(ctx, application.RegisterInput{
		Email:    "ridho@example.com",
		Password: "password123",
		FullName: "Ridho",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if regRes.AccessToken == "" || regRes.RefreshToken == "" {
		t.Fatalf("expected non-empty tokens")
	}

	// Duplicate register fails with conflict
	if _, err := svc.Register(ctx, application.RegisterInput{
		Email:    "ridho@example.com",
		Password: "password123",
		FullName: "Ridho",
	}); !errors.Is(err, sharederr.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	// Wrong password fails with unauthorized
	if _, err := svc.Login(ctx, application.LoginInput{
		Email:    "ridho@example.com",
		Password: "wrongpassword",
	}); !errors.Is(err, sharederr.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	// Refresh rotates token and revokes old one
	refreshed, err := svc.Refresh(ctx, regRes.RefreshToken)
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refreshed.RefreshToken == regRes.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}
	if _, err := svc.Refresh(ctx, regRes.RefreshToken); !errors.Is(err, sharederr.ErrUnauthorized) {
		t.Fatalf("expected old refresh token to be revoked, got %v", err)
	}

	// Logout revokes active refresh token
	if err := svc.Logout(ctx, refreshed.RefreshToken); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
	if _, err := svc.Refresh(ctx, refreshed.RefreshToken); !errors.Is(err, sharederr.ErrUnauthorized) {
		t.Fatalf("expected logged out token to be invalid, got %v", err)
	}

	// Profile update
	updated, err := svc.UpdateProfile(ctx, regRes.User.ID, application.UpdateProfileInput{
		FullName:       "Ridho Updated",
		SpiceTolerance: 3,
	})
	if err != nil {
		t.Fatalf("update profile failed: %v", err)
	}
	if updated.FullName != "Ridho Updated" || updated.SpiceTolerance != 3 {
		t.Fatalf("unexpected updated profile: %+v", updated)
	}

	// Forgot & Reset Password flow
	svc.WithPasswordReset(newMemResetRepo(), infrastructure.NewLogMailer(nil), "http://localhost:5173")
	resetURL, _, err := svc.ForgotPassword(ctx, "ridho@example.com")
	if err != nil || resetURL == "" {
		t.Fatalf("forgot password failed: url=%q err=%v", resetURL, err)
	}
	const prefix = "http://localhost:5173/reset-password?token="
	rawResetToken := resetURL[len(prefix):]

	if err := svc.ResetPassword(ctx, rawResetToken, "newpassword999"); err != nil {
		t.Fatalf("reset password failed: %v", err)
	}
	// Reusing same token fails
	if err := svc.ResetPassword(ctx, rawResetToken, "anotherpass999"); !errors.Is(err, sharederr.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on reused reset token, got %v", err)
	}
	// Login with new password succeeds
	if _, err := svc.Login(ctx, application.LoginInput{
		Email:    "ridho@example.com",
		Password: "newpassword999",
	}); err != nil {
		t.Fatalf("login with new password failed: %v", err)
	}
}
