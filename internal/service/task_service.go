package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	db "project-management/db/sqlc"
	"project-management/internal/dto"
	"project-management/internal/repository"
)

// TaskService defines the interface for task business logic
type TaskService interface {
	CreateTask(ctx context.Context, req dto.CreateTaskRequest, createdBy int64) (*dto.TaskResponse, error)
	GetTask(ctx context.Context, id int64) (*dto.TaskResponse, error)
	ListTasks(ctx context.Context) ([]dto.TaskResponse, error)
	ListMyTasks(ctx context.Context, userID int64) ([]dto.TaskResponse, error)
	UpdateTask(ctx context.Context, id int64, req dto.UpdateTaskRequest, userID int64, role string) (*dto.TaskResponse, error)
	UpdateTaskStatus(ctx context.Context, id int64, req dto.UpdateTaskStatusRequest, userID int64, role string) (*dto.TaskResponse, error)
	DeleteTask(ctx context.Context, id int64, userID int64, role string) error
	GetDashboard(ctx context.Context, userID int64, userInfo dto.UserInfo) (*dto.DashboardResponse, error)
}

type taskService struct {
	taskRepo repository.TaskRepository
}

// NewTaskService creates a new TaskService
func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{taskRepo: repo}
}

func (s *taskService) CreateTask(ctx context.Context, req dto.CreateTaskRequest, createdBy int64) (*dto.TaskResponse, error) {
	priority := db.TaskPriorityMedium
	switch req.Priority {
	case "low":
		priority = db.TaskPriorityLow
	case "high":
		priority = db.TaskPriorityHigh
	}

	var assignedTo sql.NullInt64
	if req.AssignedTo != nil {
		assignedTo = sql.NullInt64{Int64: *req.AssignedTo, Valid: true}
	}

	var dueDate sql.NullTime
	if req.DueDate != nil {
		dueDate = sql.NullTime{Time: *req.DueDate, Valid: true}
	}

	task, err := s.taskRepo.CreateTask(ctx, db.CreateTaskParams{
		Title:       req.Title,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		Status:      db.TaskStatusTodo,
		Priority:    priority,
		AssignedTo:  assignedTo,
		CreatedBy:   createdBy,
		DueDate:     dueDate,
	})
	if err != nil {
		return nil, err
	}

	return taskToResponse(task), nil
}

func (s *taskService) GetTask(ctx context.Context, id int64) (*dto.TaskResponse, error) {
	task, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return nil, errors.New("task not found")
	}
	return taskToResponse(task), nil
}

func (s *taskService) ListTasks(ctx context.Context) ([]dto.TaskResponse, error) {
	tasks, err := s.taskRepo.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	return tasksToResponse(tasks), nil
}

func (s *taskService) ListMyTasks(ctx context.Context, userID int64) ([]dto.TaskResponse, error) {
	tasks, err := s.taskRepo.ListTasksByAssignee(ctx, sql.NullInt64{Int64: userID, Valid: true})
	if err != nil {
		return nil, err
	}
	return tasksToResponse(tasks), nil
}

func (s *taskService) UpdateTask(ctx context.Context, id int64, req dto.UpdateTaskRequest, userID int64, role string) (*dto.TaskResponse, error) {
	existing, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return nil, errors.New("task not found")
	}

	// Only admin or task creator can update
	if role != "admin" && existing.CreatedBy != userID {
		return nil, errors.New("forbidden: only admin or creator can update this task")
	}

	status := existing.Status
	switch req.Status {
	case "todo":
		status = db.TaskStatusTodo
	case "in_progress":
		status = db.TaskStatusInProgress
	case "done":
		status = db.TaskStatusDone
	}

	priority := existing.Priority
	switch req.Priority {
	case "low":
		priority = db.TaskPriorityLow
	case "medium":
		priority = db.TaskPriorityMedium
	case "high":
		priority = db.TaskPriorityHigh
	}

	var assignedTo sql.NullInt64
	if req.AssignedTo != nil {
		assignedTo = sql.NullInt64{Int64: *req.AssignedTo, Valid: true}
	}

	var dueDate sql.NullTime
	if req.DueDate != nil {
		dueDate = sql.NullTime{Time: *req.DueDate, Valid: true}
	}

	task, err := s.taskRepo.UpdateTask(ctx, db.UpdateTaskParams{
		ID:          id,
		Title:       req.Title,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		Status:      status,
		Priority:    priority,
		AssignedTo:  assignedTo,
		DueDate:     dueDate,
	})
	if err != nil {
		return nil, err
	}
	return taskToResponse(task), nil
}

func (s *taskService) UpdateTaskStatus(ctx context.Context, id int64, req dto.UpdateTaskStatusRequest, userID int64, role string) (*dto.TaskResponse, error) {
	existing, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return nil, errors.New("task not found")
	}

	// Users can only update status of tasks assigned to them; admins can update any
	if role != "admin" && (!existing.AssignedTo.Valid || existing.AssignedTo.Int64 != userID) {
		return nil, errors.New("forbidden: you can only update status of tasks assigned to you")
	}

	var status db.TaskStatus
	switch req.Status {
	case "todo":
		status = db.TaskStatusTodo
	case "in_progress":
		status = db.TaskStatusInProgress
	case "done":
		status = db.TaskStatusDone
	default:
		return nil, errors.New("invalid status value")
	}

	task, err := s.taskRepo.UpdateTaskStatus(ctx, db.UpdateTaskStatusParams{
		ID:     id,
		Status: status,
	})
	if err != nil {
		return nil, err
	}
	return taskToResponse(task), nil
}

func (s *taskService) DeleteTask(ctx context.Context, id int64, userID int64, role string) error {
	existing, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return errors.New("task not found")
	}

	if role != "admin" && existing.CreatedBy != userID {
		return errors.New("forbidden: only admin or creator can delete this task")
	}

	return s.taskRepo.DeleteTask(ctx, id)
}

func (s *taskService) GetDashboard(ctx context.Context, userID int64, userInfo dto.UserInfo) (*dto.DashboardResponse, error) {
	tasks, err := s.taskRepo.ListTasksByAssignee(ctx, sql.NullInt64{Int64: userID, Valid: true})
	if err != nil {
		return nil, err
	}

	byStatus := map[string]int{
		"todo":        0,
		"in_progress": 0,
		"done":        0,
	}
	for _, t := range tasks {
		byStatus[string(t.Status)]++
	}

	return &dto.DashboardResponse{
		User:          userInfo,
		TotalAssigned: len(tasks),
		ByStatus:      byStatus,
		Tasks:         tasksToResponse(tasks),
	}, nil
}

// --- helpers ---

func taskToResponse(t db.Task) *dto.TaskResponse {
	r := &dto.TaskResponse{
		ID:        t.ID,
		Title:     t.Title,
		Status:    string(t.Status),
		Priority:  string(t.Priority),
		CreatedBy: t.CreatedBy,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
	if t.Description.Valid {
		r.Description = t.Description.String
	}
	if t.AssignedTo.Valid {
		r.AssignedTo = &t.AssignedTo.Int64
	}
	if t.DueDate.Valid {
		d := t.DueDate.Time.UTC().Truncate(time.Second)
		r.DueDate = &d
	}
	return r
}

func tasksToResponse(tasks []db.Task) []dto.TaskResponse {
	result := make([]dto.TaskResponse, 0, len(tasks))
	for _, t := range tasks {
		result = append(result, *taskToResponse(t))
	}
	return result
}
