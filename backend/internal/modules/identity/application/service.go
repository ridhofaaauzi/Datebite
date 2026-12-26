package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/datebite/backend/internal/modules/identity/domain"
	"github.com/datebite/backend/internal/platform/clock"
	sharederr "github.com/datebite/backend/internal/shared/errors"
	"github.com/datebite/backend/internal/shared/validator"
)

type ValidationError struct {
	Fields validator.ValidationErrors
}

func (e *ValidationError) Error() string {
	return sharederr.ErrValidation.Error()
}

func (e *ValidationError) Unwrap() error {
	return sharederr.ErrValidation
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

type LoginInput struct {
	Email    string
	Password string
}

type UpdateProfileInput struct {
	FullName       string
	AvatarURL      *string
	SpiceTolerance int
}

const passwordResetTTL = 30 * time.Minute

type Service struct {
	users          domain.UserRepository
	tokens         domain.RefreshTokenRepository
	resets         domain.PasswordResetRepository
	mailer         domain.EmailSender
	hasher         domain.PasswordHasher
	jwtManager     domain.TokenManager
	clock          clock.Clock
	refreshTTL     time.Duration
	frontendOrigin string
}

func NewService(
	users domain.UserRepository,
	tokens domain.RefreshTokenRepository,
	hasher domain.PasswordHasher,
	jwtManager domain.TokenManager,
	clk clock.Clock,
	refreshTTL time.Duration,
) *Service {
	return &Service{
		users:          users,
		tokens:         tokens,
		hasher:         hasher,
		jwtManager:     jwtManager,
		clock:          clk,
		refreshTTL:     refreshTTL,
		frontendOrigin: "http://localhost:5173",
	}
}

func (s *Service) WithPasswordReset(
	resets domain.PasswordResetRepository,
	mailer domain.EmailSender,
	frontendOrigin string,
) *Service {
	s.resets = resets
	s.mailer = mailer
	if strings.TrimSpace(frontendOrigin) != "" {
		s.frontendOrigin = strings.TrimRight(frontendOrigin, "/")
	}
	return s
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (*domain.AuthResult, error) {
	fields := validator.ValidationErrors{}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	fullName := strings.TrimSpace(input.FullName)

	if !validator.IsValidEmail(email) {
		fields["email"] = "Format email tidak valid"
	}
	if len(input.Password) < 8 {
		fields["password"] = "Password minimal 8 karakter"
	}
	if !validator.IsNonEmpty(fullName) {
		fields["fullName"] = "Nama lengkap wajib diisi"
	}
	if fields.HasErrors() {
		return nil, &ValidationError{Fields: fields}
	}

	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		Email:          email,
		PasswordHash:   hash,
		FullName:       fullName,
		SpiceTolerance: 1,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return s.issueSession(ctx, user)
}

func (s *Service) Login(ctx context.Context, input LoginInput) (*domain.AuthResult, error) {
	fields := validator.ValidationErrors{}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !validator.IsValidEmail(email) {
		fields["email"] = "Format email tidak valid"
	}
	if input.Password == "" {
		fields["password"] = "Password wajib diisi"
	}
	if fields.HasErrors() {
		return nil, &ValidationError{Fields: fields}
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sharederr.ErrNotFound) {
			return nil, sharederr.ErrUnauthorized
		}
		return nil, err
	}

	if err := s.hasher.Compare(user.PasswordHash, input.Password); err != nil {
		return nil, sharederr.ErrUnauthorized
	}

	return s.issueSession(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (*domain.AuthResult, error) {
	raw := strings.TrimSpace(rawRefreshToken)
	if raw == "" {
		return nil, sharederr.ErrUnauthorized
	}

	now := s.clock.Now()
	hash := s.jwtManager.HashRefreshToken(raw)
	stored, err := s.tokens.FindActiveByHash(ctx, hash, now)
	if err != nil {
		return nil, sharederr.ErrUnauthorized
	}

	if err := s.tokens.RevokeByHash(ctx, hash, now); err != nil {
		return nil, err
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil {
		return nil, sharederr.ErrUnauthorized
	}

	return s.issueSession(ctx, user)
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	raw := strings.TrimSpace(rawRefreshToken)
	if raw == "" {
		return nil
	}
	hash := s.jwtManager.HashRefreshToken(raw)
	return s.tokens.RevokeByHash(ctx, hash, s.clock.Now())
}

func (s *Service) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, input UpdateProfileInput) (*domain.User, error) {
	fields := validator.ValidationErrors{}
	fullName := strings.TrimSpace(input.FullName)
	if !validator.IsNonEmpty(fullName) {
		fields["fullName"] = "Nama lengkap wajib diisi"
	}
	if input.SpiceTolerance < 0 || input.SpiceTolerance > 3 {
		fields["spiceTolerance"] = "Toleransi pedas harus antara 0 sampai 3"
	}
	if fields.HasErrors() {
		return nil, &ValidationError{Fields: fields}
	}

	return s.users.UpdateProfile(ctx, userID, fullName, input.AvatarURL, input.SpiceTolerance)
}

func (s *Service) ForgotPassword(ctx context.Context, rawEmail string) (devResetURL string, isLiveSMTP bool, err error) {
	email := strings.ToLower(strings.TrimSpace(rawEmail))
	if !validator.IsValidEmail(email) {
		return "", false, &ValidationError{Fields: validator.ValidationErrors{"email": "Format email tidak valid"}}
	}
	if s.resets == nil {
		return "", false, fmt.Errorf("password reset repository not configured")
	}
	if s.mailer != nil {
		isLiveSMTP = s.mailer.IsLiveSMTP()
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sharederr.ErrNotFound) {
			// Anti-enumeration: return nil error even when email is not registered
			return "", isLiveSMTP, nil
		}
		return "", isLiveSMTP, err
	}

	rawToken, hashToken, err := s.jwtManager.GenerateRefreshToken()
	if err != nil {
		return "", isLiveSMTP, err
	}

	resetRecord := &domain.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: hashToken,
		ExpiresAt: s.clock.Now().Add(passwordResetTTL),
	}
	if err := s.resets.Create(ctx, resetRecord); err != nil {
		return "", isLiveSMTP, err
	}

	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.frontendOrigin, rawToken)
	if s.mailer != nil {
		if err := s.mailer.SendPasswordReset(ctx, user.Email, user.FullName, resetURL); err != nil {
			return "", isLiveSMTP, err
		}
	}

	return resetURL, isLiveSMTP, nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	fields := validator.ValidationErrors{}
	token := strings.TrimSpace(rawToken)
	if token == "" {
		fields["token"] = "Token reset password wajib diisi"
	}
	if len(newPassword) < 8 {
		fields["newPassword"] = "Password baru minimal 8 karakter"
	}
	if fields.HasErrors() {
		return &ValidationError{Fields: fields}
	}
	if s.resets == nil {
		return fmt.Errorf("password reset repository not configured")
	}

	now := s.clock.Now()
	hash := s.jwtManager.HashRefreshToken(token)
	stored, err := s.resets.FindActiveByHash(ctx, hash, now)
	if err != nil {
		return sharederr.ErrUnauthorized
	}

	newHash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	if err := s.users.UpdatePassword(ctx, stored.UserID, newHash); err != nil {
		return err
	}
	if err := s.resets.MarkUsed(ctx, stored.ID, now); err != nil {
		return err
	}
	// Revoke all existing refresh sessions for security
	_ = s.tokens.RevokeAllForUser(ctx, stored.UserID, now)
	return nil
}

func (s *Service) issueSession(ctx context.Context, user *domain.User) (*domain.AuthResult, error) {
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, err
	}

	rawRefresh, hashRefresh, err := s.jwtManager.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	rt := &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashRefresh,
		ExpiresAt: s.clock.Now().Add(s.refreshTTL),
	}
	if err := s.tokens.Create(ctx, rt); err != nil {
		return nil, err
	}

	return &domain.AuthResult{
		User:         *user,
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
	}, nil
}
