//go:build integration

package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/squad2/taskflow/internal/domain"
	"github.com/squad2/taskflow/internal/repository"
	"github.com/squad2/taskflow/internal/service"
)

// startPostgresPool boots a Postgres container with the schema applied and
// returns a connected pool.
func startPostgresPool(t *testing.T) *pgxpool.Pool {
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

	url, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("conn string: %v", err)
	}
	pool, err := repository.NewPostgresPool(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestTaskCRUDAndIsolation_Integration(t *testing.T) {
	pool := startPostgresPool(t)
	ctx := context.Background()

	users := repository.NewUserRepository(pool)
	svc := service.NewTaskService(repository.NewTaskRepository(pool))

	mkUser := func(email string) uuid.UUID {
		u, err := users.CreateUser(ctx, domain.CreateUserParams{Email: email, Name: "U", PasswordHash: "x"})
		if err != nil {
			t.Fatalf("create user: %v", err)
		}
		return u.ID
	}
	alice := mkUser("alice@example.com")
	bob := mkUser("bob@example.com")

	date := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)

	// Create two tasks for Alice.
	t1, err := svc.Create(ctx, alice, domain.CreateTaskParams{Title: "Website", Date: date, Status: domain.StatusNotStarted, Priority: domain.PriorityHigh, Tags: []string{"Work"}})
	if err != nil {
		t.Fatalf("create t1: %v", err)
	}
	if _, err := svc.Create(ctx, alice, domain.CreateTaskParams{Title: "Payment Gateway", Date: date, Status: domain.StatusInProgress, Priority: domain.PriorityLow}); err != nil {
		t.Fatalf("create t2: %v", err)
	}

	// List + search scoped to Alice.
	all, _ := svc.List(ctx, alice, domain.TaskFilter{})
	if len(all) != 2 {
		t.Fatalf("Alice list = %d, want 2", len(all))
	}
	found, _ := svc.List(ctx, alice, domain.TaskFilter{Query: "payment"})
	if len(found) != 1 {
		t.Errorf("search 'payment' = %d, want 1", len(found))
	}

	// Summary by status.
	sum, _ := svc.Summary(ctx, alice, nil, nil)
	if sum.NotStarted != 1 || sum.InProgress != 1 || sum.Total != 2 {
		t.Errorf("summary = %+v, want 1/1/0 total 2", sum)
	}

	// Partial update changes only status.
	done := domain.StatusDone
	upd, err := svc.Update(ctx, alice, t1.ID, domain.UpdateTaskParams{Status: &done})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if upd.Status != domain.StatusDone || upd.Title != "Website" {
		t.Errorf("update = %+v, want status done, title Website", upd)
	}

	// --- Isolation: Bob cannot see or touch Alice's tasks ---
	if _, err := svc.Get(ctx, bob, t1.ID); err != domain.ErrTaskNotFound {
		t.Errorf("Bob Get Alice task: err = %v, want ErrTaskNotFound", err)
	}
	if err := svc.Delete(ctx, bob, t1.ID); err != domain.ErrTaskNotFound {
		t.Errorf("Bob Delete Alice task: err = %v, want ErrTaskNotFound", err)
	}
	if bobList, _ := svc.List(ctx, bob, domain.TaskFilter{}); len(bobList) != 0 {
		t.Errorf("Bob list = %d, want 0", len(bobList))
	}

	// Delete by owner works.
	if err := svc.Delete(ctx, alice, t1.ID); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
	if _, err := svc.Get(ctx, alice, t1.ID); err != domain.ErrTaskNotFound {
		t.Errorf("get after delete: err = %v, want ErrTaskNotFound", err)
	}
}
