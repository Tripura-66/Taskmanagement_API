package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"task-management-api/models"
)

const dbTimeout = 5 * time.Second

// TaskHandler holds the database connection pool used by task API handlers.
type TaskHandler struct {
	DB *pgxpool.Pool
}

// NewTaskHandler creates a new TaskHandler instance.
func NewTaskHandler(db *pgxpool.Pool) *TaskHandler {
	return &TaskHandler{DB: db}
}

// CreateTask godoc
// @Summary      Create a new task
// @Description  Creates a new task and saves it to PostgreSQL. Status defaults to 'pending' if omitted.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        task  body      models.CreateTaskRequest  true  "Task payload"
// @Success      201   {object}  models.Task
// @Failure      400   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.TrimSpace(req.Status)

	if req.Title == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: "title cannot be empty or whitespace",
		})
		return
	}

	if req.Status == "" {
		req.Status = models.StatusPending
	}

	if !models.IsValidStatus(req.Status) {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: "status must be one of: pending, in_progress, completed",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), dbTimeout)
	defer cancel()

	query := `
		INSERT INTO tasks (title, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id, title, COALESCE(description, ''), COALESCE(status, 'pending'), created_at, updated_at
	`

	var task models.Task
	err := h.DB.QueryRow(ctx, query, req.Title, req.Description, req.Status).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		log.Printf("ERROR: CreateTask query failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to create task",
		})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetAllTasks godoc
// @Summary      Get all tasks
// @Description  Retrieves all tasks from PostgreSQL ordered by newest first.
// @Tags         tasks
// @Produce      json
// @Success      200  {array}   models.Task
// @Failure      500  {object}  models.ErrorResponse
// @Router       /tasks [get]
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), dbTimeout)
	defer cancel()

	query := `
		SELECT id, title, COALESCE(description, ''), COALESCE(status, 'pending'), created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := h.DB.Query(ctx, query)
	if err != nil {
		log.Printf("ERROR: GetAllTasks query failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to retrieve tasks",
		})
		return
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		); err != nil {
			log.Printf("ERROR: GetAllTasks scan failed: %v", err)
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error: "Failed to read task records",
			})
			return
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		log.Printf("ERROR: GetAllTasks rows iteration failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to retrieve tasks",
		})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTaskByID godoc
// @Summary      Get a task by ID
// @Description  Retrieves a single task from PostgreSQL using its numeric ID.
// @Tags         tasks
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  models.Task
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid task ID",
			Details: "id must be a positive integer",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), dbTimeout)
	defer cancel()

	query := `
		SELECT id, title, COALESCE(description, ''), COALESCE(status, 'pending'), created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	var task models.Task
	err = h.DB.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: "Task not found",
			})
			return
		}
		log.Printf("ERROR: GetTaskByID query failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to retrieve task",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTask godoc
// @Summary      Update an existing task
// @Description  Updates title, description, and status for an existing task in PostgreSQL.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path      int                       true  "Task ID"
// @Param        task  body      models.UpdateTaskRequest  true  "Updated task payload"
// @Success      200   {object}  models.Task
// @Failure      400   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid task ID",
			Details: "id must be a positive integer",
		})
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.TrimSpace(req.Status)

	if req.Title == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: "title cannot be empty or whitespace",
		})
		return
	}

	if !models.IsValidStatus(req.Status) {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Validation failed",
			Details: "status must be one of: pending, in_progress, completed",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), dbTimeout)
	defer cancel()

	query := `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
		RETURNING id, title, COALESCE(description, ''), COALESCE(status, 'pending'), created_at, updated_at
	`

	var task models.Task
	err = h.DB.QueryRow(ctx, query, req.Title, req.Description, req.Status, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error: "Task not found",
			})
			return
		}
		log.Printf("ERROR: UpdateTask query failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to update task",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask godoc
// @Summary      Delete a task
// @Description  Deletes a task from PostgreSQL using its numeric ID.
// @Tags         tasks
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  models.DeleteTaskResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid task ID",
			Details: "id must be a positive integer",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), dbTimeout)
	defer cancel()

	result, err := h.DB.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		log.Printf("ERROR: DeleteTask query failed: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to delete task",
		})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Task not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.DeleteTaskResponse{
		Message: "Task deleted successfully",
		ID:      id,
	})
}

func parseTaskID(rawID string) (int64, error) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid task ID")
	}
	return id, nil
}
