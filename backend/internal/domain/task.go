package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// TaskStatus enumerates the lifecycle states of a task.
type TaskStatus string

const (
	StatusNotStarted TaskStatus = "not_started"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

func (s TaskStatus) Valid() bool {
	switch s {
	case StatusNotStarted, StatusInProgress, StatusDone:
		return true
	}
	return false
}

// TaskPriority enumerates task priorities.
type TaskPriority string

const (
	PriorityLow  TaskPriority = "low"
	PriorityMid  TaskPriority = "mid"
	PriorityHigh TaskPriority = "high"
)

func (p TaskPriority) Valid() bool {
	switch p {
	case PriorityLow, PriorityMid, PriorityHigh:
		return true
	}
	return false
}

// Task is the core task entity.
type Task struct {
	ID          uuid.UUID    `json:"id"`
	UserID      uuid.UUID    `json:"user_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Date        time.Time    `json:"date"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	Tags        []string     `json:"tags"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// CreateTaskParams is the full set of writable task fields.
type CreateTaskParams struct {
	Title       string
	Description string
	Date        time.Time
	Status      TaskStatus
	Priority    TaskPriority
	Tags        []string
}

// UpdateTaskParams carries partial updates; nil fields are left unchanged.
type UpdateTaskParams struct {
	Title       *string
	Description *string
	Date        *time.Time
	Status      *TaskStatus
	Priority    *TaskPriority
	Tags        *[]string
}

// TaskFilter describes optional filters for listing tasks. All fields are
// optional; zero values mean "no filter on this dimension".
type TaskFilter struct {
	Date   *time.Time
	From   *time.Time
	To     *time.Time
	Status *TaskStatus
	Query  string
}

// StatusSummary counts tasks grouped by status (for the dashboard).
type StatusSummary struct {
	NotStarted int `json:"not_started"`
	InProgress int `json:"in_progress"`
	Done       int `json:"done"`
	Total      int `json:"total"`
}

var ErrTaskNotFound = errors.New("task not found")

// TaskRepository persists and queries tasks. Every method is scoped by userID
// so a user can only ever touch their own tasks.
type TaskRepository interface {
	CreateTask(ctx context.Context, userID uuid.UUID, p CreateTaskParams) (Task, error)
	GetTask(ctx context.Context, userID, taskID uuid.UUID) (Task, error)
	UpdateTask(ctx context.Context, userID, taskID uuid.UUID, p CreateTaskParams) (Task, error)
	DeleteTask(ctx context.Context, userID, taskID uuid.UUID) error
	ListTasks(ctx context.Context, userID uuid.UUID, f TaskFilter) ([]Task, error)
	SummaryByStatus(ctx context.Context, userID uuid.UUID, from, to *time.Time) (StatusSummary, error)
}
