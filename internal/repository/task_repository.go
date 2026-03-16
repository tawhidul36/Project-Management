package repository

import (
	"context"
	"database/sql"

	db "project-management/db/sqlc"
)

// TaskRepository defines the interface for task data operations
type TaskRepository interface {
	CreateTask(ctx context.Context, params db.CreateTaskParams) (db.Task, error)
	GetTaskByID(ctx context.Context, id int64) (db.Task, error)
	ListTasks(ctx context.Context) ([]db.Task, error)
	ListTasksByAssignee(ctx context.Context, assignedTo sql.NullInt64) ([]db.Task, error)
	ListTasksByCreator(ctx context.Context, createdBy int64) ([]db.Task, error)
	UpdateTask(ctx context.Context, params db.UpdateTaskParams) (db.Task, error)
	UpdateTaskStatus(ctx context.Context, params db.UpdateTaskStatusParams) (db.Task, error)
	DeleteTask(ctx context.Context, id int64) error
}

type taskRepository struct {
	queries *db.Queries
}

// NewTaskRepository creates a new TaskRepository
func NewTaskRepository(q *db.Queries) TaskRepository {
	return &taskRepository{queries: q}
}

func (r *taskRepository) CreateTask(ctx context.Context, params db.CreateTaskParams) (db.Task, error) {
	return r.queries.CreateTask(ctx, params)
}

func (r *taskRepository) GetTaskByID(ctx context.Context, id int64) (db.Task, error) {
	return r.queries.GetTaskByID(ctx, id)
}

func (r *taskRepository) ListTasks(ctx context.Context) ([]db.Task, error) {
	return r.queries.ListTasks(ctx)
}

func (r *taskRepository) ListTasksByAssignee(ctx context.Context, assignedTo sql.NullInt64) ([]db.Task, error) {
	return r.queries.ListTasksByAssignee(ctx, assignedTo)
}

func (r *taskRepository) ListTasksByCreator(ctx context.Context, createdBy int64) ([]db.Task, error) {
	return r.queries.ListTasksByCreator(ctx, createdBy)
}

func (r *taskRepository) UpdateTask(ctx context.Context, params db.UpdateTaskParams) (db.Task, error) {
	return r.queries.UpdateTask(ctx, params)
}

func (r *taskRepository) UpdateTaskStatus(ctx context.Context, params db.UpdateTaskStatusParams) (db.Task, error) {
	return r.queries.UpdateTaskStatus(ctx, params)
}

func (r *taskRepository) DeleteTask(ctx context.Context, id int64) error {
	return r.queries.DeleteTask(ctx, id)
}
