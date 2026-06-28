package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
)

// TaskService implements task CRUD, listing, and status summaries. All
// operations are scoped to the owning user.
type TaskService struct {
	tasks domain.TaskRepository
}

func NewTaskService(tasks domain.TaskRepository) *TaskService {
	return &TaskService{tasks: tasks}
}

// Create persists a new task, applying defaults for unset fields.
func (s *TaskService) Create(ctx context.Context, userID uuid.UUID, p domain.CreateTaskParams) (domain.Task, error) {
	if p.Status == "" {
		p.Status = domain.StatusNotStarted
	}
	if p.Priority == "" {
		p.Priority = domain.PriorityMid
	}
	if p.Tags == nil {
		p.Tags = []string{}
	}
	return s.tasks.CreateTask(ctx, userID, p)
}

func (s *TaskService) Get(ctx context.Context, userID, taskID uuid.UUID) (domain.Task, error) {
	return s.tasks.GetTask(ctx, userID, taskID)
}

// Update applies a partial update on top of the existing task.
func (s *TaskService) Update(ctx context.Context, userID, taskID uuid.UUID, u domain.UpdateTaskParams) (domain.Task, error) {
	current, err := s.tasks.GetTask(ctx, userID, taskID)
	if err != nil {
		return domain.Task{}, err
	}

	merged := domain.CreateTaskParams{
		Title:       current.Title,
		Description: current.Description,
		Date:        current.Date,
		Status:      current.Status,
		Priority:    current.Priority,
		Tags:        current.Tags,
	}
	if u.Title != nil {
		merged.Title = *u.Title
	}
	if u.Description != nil {
		merged.Description = *u.Description
	}
	if u.Date != nil {
		merged.Date = *u.Date
	}
	if u.Status != nil {
		merged.Status = *u.Status
	}
	if u.Priority != nil {
		merged.Priority = *u.Priority
	}
	if u.Tags != nil {
		merged.Tags = *u.Tags
	}

	return s.tasks.UpdateTask(ctx, userID, taskID, merged)
}

func (s *TaskService) Delete(ctx context.Context, userID, taskID uuid.UUID) error {
	return s.tasks.DeleteTask(ctx, userID, taskID)
}

func (s *TaskService) List(ctx context.Context, userID uuid.UUID, f domain.TaskFilter) ([]domain.Task, error) {
	return s.tasks.ListTasks(ctx, userID, f)
}

func (s *TaskService) Summary(ctx context.Context, userID uuid.UUID, from, to *time.Time) (domain.StatusSummary, error) {
	return s.tasks.SummaryByStatus(ctx, userID, from, to)
}
