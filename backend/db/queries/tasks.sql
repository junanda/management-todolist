-- name: CreateTask :one
INSERT INTO tasks (user_id, title, description, date, status, priority, tags)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM tasks WHERE id = $1 AND user_id = $2;

-- name: UpdateTask :one
UPDATE tasks
SET title = $3, description = $4, date = $5, status = $6, priority = $7, tags = $8, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1 AND user_id = $2;
