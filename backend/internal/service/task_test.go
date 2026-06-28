package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
)

type fakeTaskRepo struct {
	mu    sync.Mutex
	store map[uuid.UUID]domain.Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{store: map[uuid.UUID]domain.Task{}}
}

func (f *fakeTaskRepo) CreateTask(_ context.Context, userID uuid.UUID, p domain.CreateTaskParams) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := domain.Task{
		ID: uuid.New(), UserID: userID, Title: p.Title, Description: p.Description,
		Date: p.Date, Status: p.Status, Priority: p.Priority, Tags: p.Tags,
	}
	f.store[t.ID] = t
	return t, nil
}

func (f *fakeTaskRepo) GetTask(_ context.Context, userID, taskID uuid.UUID) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.store[taskID]
	if !ok || t.UserID != userID {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	return t, nil
}

func (f *fakeTaskRepo) UpdateTask(_ context.Context, userID, taskID uuid.UUID, p domain.CreateTaskParams) (domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.store[taskID]
	if !ok || t.UserID != userID {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	t.Title, t.Description, t.Date = p.Title, p.Description, p.Date
	t.Status, t.Priority, t.Tags = p.Status, p.Priority, p.Tags
	f.store[taskID] = t
	return t, nil
}

func (f *fakeTaskRepo) DeleteTask(_ context.Context, userID, taskID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.store[taskID]
	if !ok || t.UserID != userID {
		return domain.ErrTaskNotFound
	}
	delete(f.store, taskID)
	return nil
}

func (f *fakeTaskRepo) ListTasks(_ context.Context, userID uuid.UUID, _ domain.TaskFilter) ([]domain.Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []domain.Task
	for _, t := range f.store {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTaskRepo) SummaryByStatus(_ context.Context, userID uuid.UUID, _, _ *time.Time) (domain.StatusSummary, error) {
	return domain.StatusSummary{}, nil
}

func TestCreateAppliesDefaults(t *testing.T) {
	svc := NewTaskService(newFakeTaskRepo())
	task, err := svc.Create(context.Background(), uuid.New(), domain.CreateTaskParams{
		Title: "Test", Date: time.Now(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if task.Status != domain.StatusNotStarted {
		t.Errorf("status = %q, want not_started", task.Status)
	}
	if task.Priority != domain.PriorityMid {
		t.Errorf("priority = %q, want mid", task.Priority)
	}
	if task.Tags == nil {
		t.Error("tags should default to empty slice, not nil")
	}
}

func TestUpdateIsPartial(t *testing.T) {
	repo := newFakeTaskRepo()
	svc := NewTaskService(repo)
	userID := uuid.New()
	created, _ := svc.Create(context.Background(), userID, domain.CreateTaskParams{
		Title: "Original", Description: "desc", Date: time.Now(), Status: domain.StatusNotStarted, Priority: domain.PriorityHigh,
	})

	// Update only the status.
	newStatus := domain.StatusDone
	updated, err := svc.Update(context.Background(), userID, created.ID, domain.UpdateTaskParams{Status: &newStatus})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Status != domain.StatusDone {
		t.Errorf("status = %q, want done", updated.Status)
	}
	if updated.Title != "Original" {
		t.Errorf("title changed to %q, want unchanged", updated.Title)
	}
	if updated.Priority != domain.PriorityHigh {
		t.Errorf("priority changed to %q, want unchanged", updated.Priority)
	}
}

func TestUpdateAndDeleteNotFound(t *testing.T) {
	svc := NewTaskService(newFakeTaskRepo())
	ctx := context.Background()

	_, err := svc.Update(ctx, uuid.New(), uuid.New(), domain.UpdateTaskParams{})
	if !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("Update missing: err = %v, want ErrTaskNotFound", err)
	}
	if err := svc.Delete(ctx, uuid.New(), uuid.New()); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("Delete missing: err = %v, want ErrTaskNotFound", err)
	}
}

func TestCrossUserAccessDenied(t *testing.T) {
	repo := newFakeTaskRepo()
	svc := NewTaskService(repo)
	ctx := context.Background()
	owner, other := uuid.New(), uuid.New()

	created, _ := svc.Create(ctx, owner, domain.CreateTaskParams{Title: "private", Date: time.Now()})

	if _, err := svc.Get(ctx, other, created.ID); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("cross-user Get: err = %v, want ErrTaskNotFound", err)
	}
	if err := svc.Delete(ctx, other, created.ID); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("cross-user Delete: err = %v, want ErrTaskNotFound", err)
	}
}
