package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
	appjwt "github.com/squad2/taskflow/internal/pkg/jwt"
)

// --- in-memory fakes ---

type fakeUserRepo struct {
	mu       sync.Mutex
	byEmail  map[string]domain.User
	byID     map[uuid.UUID]domain.User
	failNext error
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{byEmail: map[string]domain.User{}, byID: map[uuid.UUID]domain.User{}}
}

func (f *fakeUserRepo) CreateUser(_ context.Context, p domain.CreateUserParams) (domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.byEmail[p.Email]; ok {
		return domain.User{}, domain.ErrEmailTaken
	}
	u := domain.User{ID: uuid.New(), Email: p.Email, Name: p.Name, PasswordHash: p.PasswordHash}
	f.byEmail[p.Email] = u
	f.byID[u.ID] = u
	return u, nil
}

func (f *fakeUserRepo) GetUserByEmail(_ context.Context, email string) (domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (f *fakeUserRepo) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

type fakeSessionStore struct {
	mu        sync.Mutex
	sessions  map[string]bool
	blacklist map[string]bool
}

func newFakeSessionStore() *fakeSessionStore {
	return &fakeSessionStore{sessions: map[string]bool{}, blacklist: map[string]bool{}}
}

func key(userID uuid.UUID, jti string) string { return userID.String() + ":" + jti }

func (f *fakeSessionStore) SaveRefreshSession(_ context.Context, u uuid.UUID, jti string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions[key(u, jti)] = true
	return nil
}

func (f *fakeSessionStore) RefreshSessionExists(_ context.Context, u uuid.UUID, jti string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sessions[key(u, jti)], nil
}

func (f *fakeSessionStore) DeleteRefreshSession(_ context.Context, u uuid.UUID, jti string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.sessions, key(u, jti))
	return nil
}

func (f *fakeSessionStore) BlacklistAccessToken(_ context.Context, jti string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blacklist[jti] = true
	return nil
}

func (f *fakeSessionStore) IsAccessTokenBlacklisted(_ context.Context, jti string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.blacklist[jti], nil
}

// --- helpers ---

func newTestService() (*AuthService, *fakeSessionStore) {
	sessions := newFakeSessionStore()
	svc := NewAuthService(newFakeUserRepo(), sessions, appjwt.NewManager("test-secret"), 15*time.Minute, 24*time.Hour)
	return svc, sessions
}

// --- tests ---

func TestRegisterThenLogin(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	reg, err := svc.Register(ctx, "Alice@Example.com ", "Alice", "Password123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if reg.User.Email != "alice@example.com" {
		t.Errorf("email not normalized: got %q", reg.User.Email)
	}
	if reg.Tokens.AccessToken == "" || reg.Tokens.RefreshToken == "" {
		t.Error("expected non-empty tokens")
	}

	// Login with the same (differently-cased) email and correct password.
	if _, err := svc.Login(ctx, "alice@example.com", "Password123"); err != nil {
		t.Errorf("Login() error = %v, want nil", err)
	}
}

func TestRegisterDuplicate(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	_, _ = svc.Register(ctx, "a@b.com", "A", "Password123")

	if _, err := svc.Register(ctx, "a@b.com", "A", "Password123"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("error = %v, want ErrEmailTaken", err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	_, _ = svc.Register(ctx, "a@b.com", "A", "Password123")

	if _, err := svc.Login(ctx, "a@b.com", "wrong"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	svc, _ := newTestService()
	// Must not leak that the user doesn't exist.
	if _, err := svc.Login(context.Background(), "nobody@b.com", "x"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
}

func TestRefreshRotatesAndPreventsReuse(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	reg, _ := svc.Register(ctx, "a@b.com", "A", "Password123")
	oldRefresh := reg.Tokens.RefreshToken

	// First refresh succeeds and issues a new refresh token.
	rotated, err := svc.Refresh(ctx, oldRefresh)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if rotated.Tokens.RefreshToken == oldRefresh {
		t.Error("expected a new refresh token after rotation")
	}

	// Reusing the old refresh token must fail (single-use rotation).
	if _, err := svc.Refresh(ctx, oldRefresh); !errors.Is(err, domain.ErrInvalidToken) {
		t.Errorf("reuse error = %v, want ErrInvalidToken", err)
	}

	// The newly issued refresh token still works.
	if _, err := svc.Refresh(ctx, rotated.Tokens.RefreshToken); err != nil {
		t.Errorf("new refresh error = %v, want nil", err)
	}
}

func TestRefreshRejectsAccessToken(t *testing.T) {
	svc, _ := newTestService()
	reg, _ := svc.Register(context.Background(), "a@b.com", "A", "Password123")

	// Passing an access token to Refresh must be rejected.
	if _, err := svc.Refresh(context.Background(), reg.Tokens.AccessToken); !errors.Is(err, domain.ErrInvalidToken) {
		t.Errorf("error = %v, want ErrInvalidToken", err)
	}
}

func TestLogoutBlacklistsAccess(t *testing.T) {
	svc, sessions := newTestService()
	ctx := context.Background()
	reg, _ := svc.Register(ctx, "a@b.com", "A", "Password123")

	claims, err := appjwt.NewManager("test-secret").Parse(reg.Tokens.AccessToken)
	if err != nil {
		t.Fatalf("parse access: %v", err)
	}

	if err := svc.Logout(ctx, claims.ID, claims.ExpiresAt.Time, reg.Tokens.RefreshToken); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}

	blacklisted, _ := sessions.IsAccessTokenBlacklisted(ctx, claims.ID)
	if !blacklisted {
		t.Error("access token should be blacklisted after logout")
	}
	// Refresh session should be gone too.
	userID, _ := uuid.Parse(claims.Subject)
	refreshClaims, _ := appjwt.NewManager("test-secret").Parse(reg.Tokens.RefreshToken)
	if exists, _ := sessions.RefreshSessionExists(ctx, userID, refreshClaims.ID); exists {
		t.Error("refresh session should be removed after logout")
	}
}
