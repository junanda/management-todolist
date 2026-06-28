// Command seed creates a demo user and sample tasks for local development.
// It is idempotent: re-running it will not duplicate data.
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/squad2/taskflow/internal/config"
	"github.com/squad2/taskflow/internal/domain"
	"github.com/squad2/taskflow/internal/pkg/hash"
	"github.com/squad2/taskflow/internal/repository"
)

const (
	demoEmail    = "demo@taskflow.app"
	demoPassword = "Password123!"
	demoName     = "Demo User"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx := context.Background()
	pool, err := repository.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	users := repository.NewUserRepository(pool)
	tasks := repository.NewTaskRepository(pool)

	user, err := users.GetUserByEmail(ctx, demoEmail)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		pw, hashErr := hash.Password(demoPassword)
		if hashErr != nil {
			log.Fatalf("hash password: %v", hashErr)
		}
		user, err = users.CreateUser(ctx, domain.CreateUserParams{
			Email: demoEmail, Name: demoName, PasswordHash: pw,
		})
		if err != nil {
			log.Fatalf("create user: %v", err)
		}
		log.Printf("created demo user %s", demoEmail)
	case err != nil:
		log.Fatalf("lookup user: %v", err)
	default:
		log.Printf("demo user %s already exists", demoEmail)
	}

	existing, err := tasks.ListTasks(ctx, user.ID, domain.TaskFilter{})
	if err != nil {
		log.Fatalf("list tasks: %v", err)
	}
	if len(existing) > 0 {
		log.Printf("user already has %d task(s); skipping task seed", len(existing))
	} else {
		for _, p := range sampleTasks() {
			if _, err := tasks.CreateTask(ctx, user.ID, p); err != nil {
				log.Fatalf("create task: %v", err)
			}
		}
		log.Printf("seeded %d sample tasks", len(sampleTasks()))
	}

	log.Printf("done — log in with %s / %s", demoEmail, demoPassword)
}

func sampleTasks() []domain.CreateTaskParams {
	d := func(s string) time.Time {
		t, _ := time.Parse("2006-01-02", s)
		return t
	}
	return []domain.CreateTaskParams{
		{Title: "Website Development", Description: "Build the marketing site", Date: d("2026-11-17"), Status: domain.StatusNotStarted, Priority: domain.PriorityHigh, Tags: []string{"Work"}},
		{Title: "Update Contact Form", Description: "Add validation", Date: d("2026-11-18"), Status: domain.StatusNotStarted, Priority: domain.PriorityMid, Tags: []string{"Work"}},
		{Title: "Do back exercises", Description: "15 minutes", Date: d("2026-11-17"), Status: domain.StatusInProgress, Priority: domain.PriorityMid, Tags: []string{"Health"}},
		{Title: "Integrate Payment Gateway", Description: "Stripe integration", Date: d("2026-11-17"), Status: domain.StatusInProgress, Priority: domain.PriorityLow, Tags: []string{"Work"}},
		{Title: "Visit a dermatologist", Description: "Annual checkup", Date: d("2026-11-17"), Status: domain.StatusDone, Priority: domain.PriorityHigh, Tags: []string{"Health"}},
	}
}
