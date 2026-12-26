package domain

import (
	"context"
	"time"
)

type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	PasswordHash   string    `json:"-"`
	FullName       string    `json:"fullName"`
	AvatarURL      *string   `json:"avatarUrl,omitempty"`
	SpiceTolerance int       `json:"spiceTolerance"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type PasswordResetToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

type AuthResult struct {
	User         User   `json:"user"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"-"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	UpdateProfile(ctx context.Context, id, fullName string, avatarURL *string, spiceTolerance int) (*User, error)
	UpdatePassword(ctx context.Context, id, passwordHash string) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	FindActiveByHash(ctx context.Context, tokenHash string, now time.Time) (*RefreshToken, error)
	RevokeByHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error
}

type PasswordResetRepository interface {
	Create(ctx context.Context, token *PasswordResetToken) error
	FindActiveByHash(ctx context.Context, tokenHash string, now time.Time) (*PasswordResetToken, error)
	MarkUsed(ctx context.Context, id string, usedAt time.Time) error
}

type EmailSender interface {
	IsLiveSMTP() bool
	SendPasswordReset(ctx context.Context, toEmail, fullName, resetURL string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenManager interface {
	GenerateAccessToken(userID string) (string, error)
	VerifyAccessToken(tokenString string) (string, error)
	GenerateRefreshToken() (raw string, hash string, err error)
	HashRefreshToken(raw string) string
}
