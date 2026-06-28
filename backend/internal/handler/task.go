package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/squad2/taskflow/internal/domain"
	mw "github.com/squad2/taskflow/internal/middleware"
	"github.com/squad2/taskflow/internal/pkg/response"
	"github.com/squad2/taskflow/internal/service"
)

const dateLayout = "2006-01-02"

// TaskHandler exposes task CRUD, listing, and summary endpoints.
type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

// RegisterRoutes mounts the task endpoints onto r, all behind the authenticator.
func (h *TaskHandler) RegisterRoutes(r chi.Router, authenticator func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authenticator)
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/summary", h.Summary)
		r.Get("/{id}", h.Get)
		r.Patch("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// --- DTOs ---

type createTaskRequest struct {
	Title       string   `json:"title" validate:"required,max=200"`
	Description string   `json:"description" validate:"max=5000"`
	Date        string   `json:"date" validate:"required,datetime=2006-01-02"`
	Status      string   `json:"status" validate:"omitempty,oneof=not_started in_progress done"`
	Priority    string   `json:"priority" validate:"omitempty,oneof=low mid high"`
	Tags        []string `json:"tags" validate:"omitempty,dive,max=50"`
}

type updateTaskRequest struct {
	Title       *string   `json:"title" validate:"omitempty,max=200"`
	Description *string   `json:"description" validate:"omitempty,max=5000"`
	Date        *string   `json:"date" validate:"omitempty,datetime=2006-01-02"`
	Status      *string   `json:"status" validate:"omitempty,oneof=not_started in_progress done"`
	Priority    *string   `json:"priority" validate:"omitempty,oneof=low mid high"`
	Tags        *[]string `json:"tags" validate:"omitempty,dive,max=50"`
}

type taskResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Date        string    `json:"date"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func toTaskResponse(t domain.Task) taskResponse {
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return taskResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Date:        t.Date.Format(dateLayout),
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		Tags:        tags,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

// --- handlers ---

// Create godoc
// @Summary  Create a task
// @Tags     tasks
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    request body     createTaskRequest true "Task to create"
// @Success  201     {object} taskResponse
// @Failure  401     {object} response.ErrorBody
// @Failure  422     {object} response.ErrorBody
// @Router   /tasks [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := mw.UserIDFromContext(r.Context())
	if !ok {
		unauthorized(w)
		return
	}
	var req createTaskRequest
	if !decodeAndValidate(w, r, &req) {
		return
	}
	date, _ := time.Parse(dateLayout, req.Date) // already validated

	task, err := h.tasks.Create(r.Context(), userID, domain.CreateTaskParams{
		Title:       req.Title,
		Description: req.Description,
		Date:        date,
		Status:      domain.TaskStatus(req.Status),
		Priority:    domain.TaskPriority(req.Priority),
		Tags:        req.Tags,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, toTaskResponse(task))
}

// List godoc
// @Summary  List tasks (with optional filters)
// @Tags     tasks
// @Security BearerAuth
// @Produce  json
// @Param    date   query    string false "Exact date (YYYY-MM-DD)"
// @Param    from   query    string false "Range start (YYYY-MM-DD)"
// @Param    to     query    string false "Range end (YYYY-MM-DD)"
// @Param    status query    string false "Status filter" Enums(not_started, in_progress, done)
// @Param    q      query    string false "Search in title/description"
// @Success  200    {object} map[string]interface{}
// @Failure  400    {object} response.ErrorBody
// @Router   /tasks [get]
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := mw.UserIDFromContext(r.Context())
	if !ok {
		unauthorized(w)
		return
	}

	q := r.URL.Query()
	filter := domain.TaskFilter{Query: q.Get("q")}

	for param, dst := range map[string]**time.Time{
		"date": &filter.Date,
		"from": &filter.From,
		"to":   &filter.To,
	} {
		if v := q.Get(param); v != "" {
			t, err := time.Parse(dateLayout, v)
			if err != nil {
				badRequest(w, "INVALID_DATE", "invalid '"+param+"' date, expected YYYY-MM-DD")
				return
			}
			*dst = &t
		}
	}

	if s := q.Get("status"); s != "" {
		status := domain.TaskStatus(s)
		if !status.Valid() {
			badRequest(w, "INVALID_STATUS", "invalid status filter")
			return
		}
		filter.Status = &status
	}

	tasks, err := h.tasks.List(r.Context(), userID, filter)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	items := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, toTaskResponse(t))
	}
	response.JSON(w, http.StatusOK, map[string]any{"tasks": items, "count": len(items)})
}

// Summary godoc
// @Summary  Task count grouped by status
// @Tags     tasks
// @Security BearerAuth
// @Produce  json
// @Param    from query    string false "Range start (YYYY-MM-DD)"
// @Param    to   query    string false "Range end (YYYY-MM-DD)"
// @Success  200  {object} domain.StatusSummary
// @Router   /tasks/summary [get]
func (h *TaskHandler) Summary(w http.ResponseWriter, r *http.Request) {
	userID, ok := mw.UserIDFromContext(r.Context())
	if !ok {
		unauthorized(w)
		return
	}

	var from, to *time.Time
	q := r.URL.Query()
	for param, dst := range map[string]**time.Time{"from": &from, "to": &to} {
		if v := q.Get(param); v != "" {
			t, err := time.Parse(dateLayout, v)
			if err != nil {
				badRequest(w, "INVALID_DATE", "invalid '"+param+"' date, expected YYYY-MM-DD")
				return
			}
			*dst = &t
		}
	}

	summary, err := h.tasks.Summary(r.Context(), userID, from, to)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

// Get godoc
// @Summary  Get a task by id
// @Tags     tasks
// @Security BearerAuth
// @Produce  json
// @Param    id  path     string true "Task ID"
// @Success  200 {object} taskResponse
// @Failure  404 {object} response.ErrorBody
// @Router   /tasks/{id} [get]
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, taskID, ok := h.userAndTaskID(w, r)
	if !ok {
		return
	}
	task, err := h.tasks.Get(r.Context(), userID, taskID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, toTaskResponse(task))
}

// Update godoc
// @Summary  Update a task (partial)
// @Tags     tasks
// @Security BearerAuth
// @Accept   json
// @Produce  json
// @Param    id      path     string            true "Task ID"
// @Param    request body     updateTaskRequest true "Fields to update"
// @Success  200     {object} taskResponse
// @Failure  404     {object} response.ErrorBody
// @Router   /tasks/{id} [patch]
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, taskID, ok := h.userAndTaskID(w, r)
	if !ok {
		return
	}
	var req updateTaskRequest
	if !decodeAndValidate(w, r, &req) {
		return
	}

	update := domain.UpdateTaskParams{
		Title:       req.Title,
		Description: req.Description,
		Tags:        req.Tags,
	}
	if req.Date != nil {
		d, _ := time.Parse(dateLayout, *req.Date)
		update.Date = &d
	}
	if req.Status != nil {
		s := domain.TaskStatus(*req.Status)
		update.Status = &s
	}
	if req.Priority != nil {
		p := domain.TaskPriority(*req.Priority)
		update.Priority = &p
	}

	task, err := h.tasks.Update(r.Context(), userID, taskID, update)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, toTaskResponse(task))
}

// Delete godoc
// @Summary  Delete a task
// @Tags     tasks
// @Security BearerAuth
// @Param    id path string true "Task ID"
// @Success  204
// @Failure  404 {object} response.ErrorBody
// @Router   /tasks/{id} [delete]
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, taskID, ok := h.userAndTaskID(w, r)
	if !ok {
		return
	}
	if err := h.tasks.Delete(r.Context(), userID, taskID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) userAndTaskID(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := mw.UserIDFromContext(r.Context())
	if !ok {
		unauthorized(w)
		return uuid.Nil, uuid.Nil, false
	}
	taskID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		badRequest(w, "INVALID_ID", "invalid task id")
		return uuid.Nil, uuid.Nil, false
	}
	return userID, taskID, true
}

func badRequest(w http.ResponseWriter, code, msg string) {
	response.Error(w, http.StatusBadRequest, code, msg, nil)
}

func unauthorized(w http.ResponseWriter) {
	response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
}
