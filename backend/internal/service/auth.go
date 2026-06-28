// Package service contains business logic. It depends only on domain
// interfaces, never on concrete data stores or the HTTP layer.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
	"github.com/squad2/taskflow/internal/pkg/hash"
	"github.com/squad2/taskflow/internal/pkg/jwt"
)

// AuthService implements registration, login, token refresh, and logout.
type AuthService struct {
	users      domain.UserRepository
	sessions   domain.SessionStore
	jwt        *jwt.Manager
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthService(
	users domain.UserRepository,
	sessions domain.SessionStore,
	jwtMgr *jwt.Manager,
	accessTTL, refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		users:      users,
		sessions:   sessions,
		jwt:        jwtMgr,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

// TokenPair is an issued access + refresh token with their expiries.
type TokenPair struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

// AuthResult bundles a user with freshly issued tokens.
type AuthResult struct {
	User   domain.User
	Tokens TokenPair
}

// Register creates a new user and issues an initial token pair.
func (s *AuthService) Register(ctx context.Context, email, name, password string) (AuthResult, error) {
	pwHash, err := hash.Password(password)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.users.CreateUser(ctx, domain.CreateUserParams{
		Email:        normalizeEmail(email),
		Name:         strings.TrimSpace(name),
		PasswordHash: pwHash,
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.issue(ctx, user)
}

// Login verifies credentials and issues a token pair.
func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	user, err := s.users.GetUserByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// Avoid leaking which emails exist.
			return AuthResult{}, domain.ErrInvalidCredentials
		}
		return AuthResult{}, err
	}
	if !hash.Compare(user.PasswordHash, password) {
		return AuthResult{}, domain.ErrInvalidCredentials
	}
	return s.issue(ctx, user)
}

// Refresh validates a refresh token, rotates it (single-use), and issues a new pair.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (AuthResult, error) {
	claims, err := s.jwt.Parse(refreshToken)
	if err != nil || claims.Type != jwt.RefreshToken {
		return AuthResult{}, domain.ErrInvalidToken
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return AuthResult{}, domain.ErrInvalidToken
	}

	exists, err := s.sessions.RefreshSessionExists(ctx, userID, claims.ID)
	if err != nil {
		return AuthResult{}, err
	}
	if !exists {
		// Token reuse or revoked session.
		return AuthResult{}, domain.ErrInvalidToken
	}

	// Rotate: invalidate the presented refresh token before issuing a new one.
	if err := s.sessions.DeleteRefreshSession(ctx, userID, claims.ID); err != nil {
		return AuthResult{}, err
	}

	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		return AuthResult{}, err
	}
	return s.issue(ctx, user)
}

// Logout revokes the current access token and removes the refresh session.
func (s *AuthService) Logout(ctx context.Context, accessJTI string, accessExpiresAt time.Time, refreshToken string) error {
	if err := s.sessions.BlacklistAccessToken(ctx, accessJTI, time.Until(accessExpiresAt)); err != nil {
		return err
	}
	if refreshToken == "" {
		return nil
	}
	if claims, err := s.jwt.Parse(refreshToken); err == nil && claims.Type == jwt.RefreshToken {
		if userID, err := uuid.Parse(claims.Subject); err == nil {
			_ = s.sessions.DeleteRefreshSession(ctx, userID, claims.ID)
		}
	}
	return nil
}

// GetUser returns the user with the given id.
func (s *AuthService) GetUser(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	return s.users.GetUserByID(ctx, userID)
}

// issue generates a token pair and persists the refresh session.
func (s *AuthService) issue(ctx context.Context, user domain.User) (AuthResult, error) {
	access, err := s.jwt.Generate(user.ID, jwt.AccessToken, s.accessTTL)
	if err != nil {
		return AuthResult{}, err
	}
	refresh, err := s.jwt.Generate(user.ID, jwt.RefreshToken, s.refreshTTL)
	if err != nil {
		return AuthResult{}, err
	}
	if err := s.sessions.SaveRefreshSession(ctx, user.ID, refresh.JTI, s.refreshTTL); err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User: user,
		Tokens: TokenPair{
			AccessToken:      access.Token,
			AccessExpiresAt:  access.ExpiresAt,
			RefreshToken:     refresh.Token,
			RefreshExpiresAt: refresh.ExpiresAt,
		},
	}, nil
}

func normalizeEmail(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}
