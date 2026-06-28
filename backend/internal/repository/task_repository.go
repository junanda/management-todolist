package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/squad2/taskflow/internal/domain"
	"github.com/squad2/taskflow/internal/repository/sqlc"
)

// TaskRepository is a PostgreSQL-backed domain.TaskRepository. Simple CRUD uses
// sqlc; dynamic listing/summary use hand-written queries on the pool.
type TaskRepository struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool, q: sqlc.New(pool)}
}

func (r *TaskRepository) CreateTask(ctx context.Context, userID uuid.UUID, p domain.CreateTaskParams) (domain.Task, error) {
	row, err := r.q.CreateTask(ctx, sqlc.CreateTaskParams{
		UserID:      userID,
		Title:       p.Title,
		Description: p.Description,
		Date:        p.Date,
		Status:      sqlc.TaskStatus(p.Status),
		Priority:    sqlc.TaskPriority(p.Priority),
		Tags:        p.Tags,
	})
	if err != nil {
		return domain.Task{}, err
	}
	return toDomainTask(row), nil
}

func (r *TaskRepository) GetTask(ctx context.Context, userID, taskID uuid.UUID) (domain.Task, error) {
	row, err := r.q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{ID: taskID, UserID: userID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, domain.ErrTaskNotFound
		}
		return domain.Task{}, err
	}
	return toDomainTask(row), nil
}

func (r *TaskRepository) UpdateTask(ctx context.Context, userID, taskID uuid.UUID, p domain.CreateTaskParams) (domain.Task, error) {
	row, err := r.q.UpdateTask(ctx, sqlc.UpdateTaskParams{
		ID:          taskID,
		UserID:      userID,
		Title:       p.Title,
		Description: p.Description,
		Date:        p.Date,
		Status:      sqlc.TaskStatus(p.Status),
		Priority:    sqlc.TaskPriority(p.Priority),
		Tags:        p.Tags,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Task{}, domain.ErrTaskNotFound
		}
		return domain.Task{}, err
	}
	return toDomainTask(row), nil
}

func (r *TaskRepository) DeleteTask(ctx context.Context, userID, taskID uuid.UUID) error {
	affected, err := r.q.DeleteTask(ctx, sqlc.DeleteTaskParams{ID: taskID, UserID: userID})
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

func (r *TaskRepository) ListTasks(ctx context.Context, userID uuid.UUID, f domain.TaskFilter) ([]domain.Task, error) {
	var sb strings.Builder
	sb.WriteString(`SELECT id, user_id, title, description, date, status, priority, tags, created_at, updated_at
		FROM tasks WHERE user_id = $1`)
	args := []any{userID}

	add := func(clause string, value any) {
		args = append(args, value)
		sb.WriteString(fmt.Sprintf(clause, len(args)))
	}
	if f.Date != nil {
		add(" AND date = $%d", *f.Date)
	}
	if f.From != nil {
		add(" AND date >= $%d", *f.From)
	}
	if f.To != nil {
		add(" AND date <= $%d", *f.To)
	}
	if f.Status != nil {
		add(" AND status = $%d::task_status", string(*f.Status))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		sb.WriteString(fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", len(args), len(args)))
	}
	sb.WriteString(" ORDER BY date ASC, created_at ASC")

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Date,
			&t.Status, &t.Priority, &t.Tags, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *TaskRepository) SummaryByStatus(ctx context.Context, userID uuid.UUID, from, to *time.Time) (domain.StatusSummary, error) {
	var sb strings.Builder
	sb.WriteString("SELECT status, COUNT(*) FROM tasks WHERE user_id = $1")
	args := []any{userID}
	if from != nil {
		args = append(args, *from)
		sb.WriteString(fmt.Sprintf(" AND date >= $%d", len(args)))
	}
	if to != nil {
		args = append(args, *to)
		sb.WriteString(fmt.Sprintf(" AND date <= $%d", len(args)))
	}
	sb.WriteString(" GROUP BY status")

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return domain.StatusSummary{}, err
	}
	defer rows.Close()

	var summary domain.StatusSummary
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return domain.StatusSummary{}, err
		}
		switch domain.TaskStatus(status) {
		case domain.StatusNotStarted:
			summary.NotStarted = count
		case domain.StatusInProgress:
			summary.InProgress = count
		case domain.StatusDone:
			summary.Done = count
		}
		summary.Total += count
	}
	return summary, rows.Err()
}

func toDomainTask(t sqlc.Task) domain.Task {
	return domain.Task{
		ID:          t.ID,
		UserID:      t.UserID,
		Title:       t.Title,
		Description: t.Description,
		Date:        t.Date,
		Status:      domain.TaskStatus(t.Status),
		Priority:    domain.TaskPriority(t.Priority),
		Tags:        t.Tags,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}
