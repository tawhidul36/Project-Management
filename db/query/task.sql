-- name: CreateTask :one
INSERT INTO tasks (title, description, status, priority, assigned_to, created_by, due_date)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM tasks
WHERE id = $1 LIMIT 1;

-- name: ListTasks :many
SELECT * FROM tasks
ORDER BY created_at DESC;

-- name: ListTasksByAssignee :many
SELECT * FROM tasks
WHERE assigned_to = $1
ORDER BY created_at DESC;

-- name: ListTasksByCreator :many
SELECT * FROM tasks
WHERE created_by = $1
ORDER BY created_at DESC;

-- name: UpdateTask :one
UPDATE tasks
SET title = $2,
    description = $3,
    status = $4,
    priority = $5,
    assigned_to = $6,
    due_date = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateTaskStatus :one
UPDATE tasks
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = $1;
