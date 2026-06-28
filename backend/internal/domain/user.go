// Package domain holds core entities and the interfaces the service layer
// depends on. It has no knowledge of HTTP, SQL, or Redis.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// User is the core user entity. PasswordHash is never serialized.
type User struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	PasswordHash  string    `json:"-"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Domain-level errors, mapped to HTTP status codes by the handler layer.
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
)
