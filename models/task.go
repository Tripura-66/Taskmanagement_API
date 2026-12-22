package models

import "time"

// Allowed task status values.
const (
	StatusPending    = "pending"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
)

// IsValidStatus returns true if the provided status is one of the allowed values.
func IsValidStatus(status string) bool {
	switch status {
	case StatusPending, StatusInProgress, StatusCompleted:
		return true
	default:
		return false
	}
}

// Task represents a task record stored in PostgreSQL.
type Task struct {
	ID          int64     `json:"id" example:"1"`
	Title       string    `json:"title" example:"Learn Go and PostgreSQL"`
	Description string    `json:"description" example:"Build a Task Management REST API with Swagger docs"`
	Status      string    `json:"status" example:"pending" enums:"pending,in_progress,completed"`
	CreatedAt   time.Time `json:"created_at" example:"2026-12-22T10:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-12-22T10:00:00Z"`
}

// CreateTaskRequest represents the JSON body used to create a new task.
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,max=150" example:"Learn Go and PostgreSQL"`
	Description string `json:"description" example:"Build a Task Management REST API with Swagger docs"`
	Status      string `json:"status" example:"pending" enums:"pending,in_progress,completed"`
}

// UpdateTaskRequest represents the JSON body used to update an existing task.
type UpdateTaskRequest struct {
	Title       string `json:"title" binding:"required,max=150" example:"Master Go and PostgreSQL"`
	Description string `json:"description" example:"Completed full CRUD API with Swagger documentation"`
	Status      string `json:"status" binding:"required" example:"in_progress" enums:"pending,in_progress,completed"`
}

// ErrorResponse represents a standard error JSON response.
type ErrorResponse struct {
	Error   string `json:"error" example:"Invalid request"`
	Details string `json:"details,omitempty" example:"status must be one of: pending, in_progress, completed"`
}

// DeleteTaskResponse represents the JSON response returned after deleting a task.
type DeleteTaskResponse struct {
	Message string `json:"message" example:"Task deleted successfully"`
	ID      int64  `json:"id" example:"1"`
}
