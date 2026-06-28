//go:build integration

package service_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/squad2/taskflow/internal/domain"
	"github.com/squad2/taskflow/internal/pkg/hash"
	appjwt "github.com/squad2/taskflow/internal/pkg/jwt"
	"github.com/squad2/taskflow/internal/repository"
	"github.com/squad2/taskflow/internal/service"
)

// migrationPath resolves the init migration relative to this test file.
func migrationPath(t *testing.T) string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve caller path")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "db", "migrations", "000001_init.up.sql")
}

// setupAuthService spins real Postgres + Redis containers and wires the real
// repositories and service against them.
func setupAuthService(t *testing.T) *service.AuthService {
	t.Helper()
	ctx := context.Background()

	pgC, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("taskflow"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.WithInitScripts(migrationPath(t)),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = pgC.Terminate(ctx) })

	pgURL, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres conn string: %v", err)
	}

	redisC, err := tcredis.Run(ctx, "redis:7-alpine")
	if err != nil {
		t.Fatalf("start redis: %v", err)
	}
	t.Cleanup(func() { _ = redisC.Terminate(ctx) })

	redisURL, err := redisC.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("redis conn string: %v", err)
	}

	pool, err := repository.NewPostgresPool(ctx, pgURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	t.Cleanup(pool.Close)

	rdb, err := repository.NewRedisClient(ctx, redisURL)
	if err != nil {
		t.Fatalf("connect redis: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })

	return service.NewAuthService(
		repository.NewUserRepository(pool),
		repository.NewSessionStore(rdb),
		appjwt.NewManager("integration-secret"),
		15*time.Minute, 24*time.Hour,
	)
}

func TestAuthFlow_Integration(t *testing.T) {
	svc := setupAuthService(t)
	ctx := context.Background()

	// Register persists a user with a hashed (not plaintext) password.
	reg, err := svc.Register(ctx, "alice@example.com", "Alice", "Password123")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if reg.User.ID.String() == "" {
		t.Fatal("expected a persisted user id")
	}

	// Login succeeds against the real DB.
	if _, err := svc.Login(ctx, "alice@example.com", "Password123"); err != nil {
		t.Fatalf("Login: %v", err)
	}

	// Duplicate registration is rejected by the unique constraint.
	if _, err := svc.Register(ctx, "alice@example.com", "Alice", "Password123"); err != domain.ErrEmailTaken {
		t.Fatalf("duplicate register error = %v, want ErrEmailTaken", err)
	}

	// Refresh rotation: old token becomes unusable after first use.
	rotated, err := svc.Refresh(ctx, reg.Tokens.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if _, err := svc.Refresh(ctx, reg.Tokens.RefreshToken); err != domain.ErrInvalidToken {
		t.Fatalf("reused refresh error = %v, want ErrInvalidToken", err)
	}

	// Logout blacklists the access token in real Redis.
	claims, _ := appjwt.NewManager("integration-secret").Parse(rotated.Tokens.AccessToken)
	if err := svc.Logout(ctx, claims.ID, claims.ExpiresAt.Time, rotated.Tokens.RefreshToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	// Sanity: stored hash verifies and is not the plaintext.
	user, err := svc.GetUser(ctx, reg.User.ID)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if user.PasswordHash == "Password123" || !hash.Compare(user.PasswordHash, "Password123") {
		t.Error("stored password is not a valid bcrypt hash of the plaintext")
	}
}
