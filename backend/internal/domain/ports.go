package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CreateUserParams carries the data needed to persist a new user.
type CreateUserParams struct {
	Email        string
	Name         string
	PasswordHash string
}

// UserRepository persists and retrieves users.
type UserRepository interface {
	CreateUser(ctx context.Context, p CreateUserParams) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
}

// SessionStore manages refresh-token sessions and access-token revocation,
// backed by a fast store (Redis).
type SessionStore interface {
	SaveRefreshSession(ctx context.Context, userID uuid.UUID, jti string, ttl time.Duration) error
	RefreshSessionExists(ctx context.Context, userID uuid.UUID, jti string) (bool, error)
	DeleteRefreshSession(ctx context.Context, userID uuid.UUID, jti string) error
	BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}
