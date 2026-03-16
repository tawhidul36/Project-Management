package dto

import "time"

// CreateTaskRequest holds data for creating a new task
type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=2"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"` // low, medium, high
	AssignedTo  *int64     `json:"assigned_to"`
	DueDate     *time.Time `json:"due_date"`
}

// UpdateTaskRequest holds data for updating an existing task
type UpdateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=2"`
	Description string     `json:"description"`
	Status      string     `json:"status"`   // todo, in_progress, done
	Priority    string     `json:"priority"` // low, medium, high
	AssignedTo  *int64     `json:"assigned_to"`
	DueDate     *time.Time `json:"due_date"`
}

// UpdateTaskStatusRequest holds data for updating only the task status
type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// TaskResponse is the API response for a task
type TaskResponse struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	AssignedTo  *int64     `json:"assigned_to"`
	CreatedBy   int64      `json:"created_by"`
	DueDate     *time.Time `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// DashboardResponse is the user dashboard summary
type DashboardResponse struct {
	User          UserInfo       `json:"user"`
	TotalAssigned int            `json:"total_assigned"`
	ByStatus      map[string]int `json:"by_status"`
	Tasks         []TaskResponse `json:"tasks"`
}
