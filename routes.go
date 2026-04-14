package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// RouteConfig contains all route configurations
type RouteConfig struct {
	Echo *echo.Echo
}

// InitializeRoutes sets up all application routes with middleware
func InitializeRoutes(e *echo.Echo) {
	// Global middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// CORS configuration
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		ExposeHeaders: []string{
			echo.HeaderContentLength,
		},
		MaxAge: 86400,
	}))

	// Request ID middleware for tracking
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		TargetHeader: "X-Request-ID",
		Generator: func() string {
			return generateRequestID()
		},
	}))

	// Rate limiting middleware (optional)
	// e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(100)))

	// Custom error handler
	e.HTTPErrorHandler = customErrorHandler

	// Public routes (no auth required)
	publicGroup := e.Group("")
	{
		publicGroup.GET("/health", healthCheck)
		publicGroup.GET("/status", statusCheck)
	}

	// Task routes
	taskGroup := e.Group("/api/v1/tasks")
	{
		// Apply task-specific middleware
		taskGroup.Use(requestValidationMiddleware)

		// Create task
		taskGroup.POST("", createTaskRoute)

		// List tasks
		taskGroup.GET("", listTasksRoute)

		// Get single task
		taskGroup.GET("/:id", getTaskRoute)

		// Update task
		taskGroup.PUT("/:id", updateTaskRoute)

		// Delete task
		taskGroup.DELETE("/:id", deleteTaskRoute)

		// Bulk delete (additional feature)
		taskGroup.POST("/bulk/delete", bulkDeleteTasksRoute)
	}

	// API documentation
	e.GET("/api/docs", apiDocsHandler)

	// 404 handler
	e.RouteNotFound("", notFoundHandler)
}

// ============ Health Check Routes ============

// healthCheck returns the server health status
func healthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status": "healthy",
		"timestamp": getCurrentTimestamp(),
	})
}

// statusCheck provides detailed status information
func statusCheck(c echo.Context) error {
	dbHealth := "connected"
	if db == nil {
		dbHealth = "disconnected"
	} else if err := db.Ping(); err != nil {
		dbHealth = "error"
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"status": "ok",
		"database": dbHealth,
		"timestamp": getCurrentTimestamp(),
		"version": "1.0.0",
	})
}

// ============ Task Routes ============

// createTaskRoute handles POST /api/v1/tasks
func createTaskRoute(c echo.Context) error {
	req := new(CreateTaskRequest)

	// Bind and validate request
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	// Validate required fields
	if validationErrors := validateCreateTaskRequest(req); len(validationErrors) > 0 {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: validationErrors,
		})
	}

	// Sanitize input
	req.Title = sanitizeString(req.Title)
	req.Description = sanitizeString(req.Description)
	req.Status = sanitizeString(req.Status)

	// Call handler
	task, err := addTask(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to create task",
			Details: err.Error(),
		})
	}

	c.Response().Header().Set("Location", "/api/v1/tasks/"+string(rune(task.ID)))
	return c.JSON(http.StatusCreated, task)
}

// listTasksRoute handles GET /api/v1/tasks
func listTasksRoute(c echo.Context) error {
	// Extract query parameters
	page := c.QueryParam("page")
	limit := c.QueryParam("limit")
	status := c.QueryParam("status")
	sortBy := c.QueryParam("sort_by")
	order := c.QueryParam("order")

	// Set defaults
	if page == "" {
		page = "1"
	}
	if limit == "" {
		limit = "20"
	}
	if order == "" {
		order = "DESC"
	}

	// Validate pagination parameters
	pageNum, limitNum, err := validatePaginationParams(page, limit)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_PAGINATION",
			Message: "Invalid pagination parameters",
			Details: err.Error(),
		})
	}

	// Call handler with filters
	tasks, total, err := getAllTasksWithFilters(pageNum, limitNum, status, sortBy, order)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to fetch tasks",
			Details: err.Error(),
		})
	}

	// Return response with pagination metadata
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": tasks,
		"pagination": map[string]interface{}{
			"page": pageNum,
			"limit": limitNum,
			"total": total,
			"pages": (total + limitNum - 1) / limitNum,
		},
	})
}

// getTaskRoute handles GET /api/v1/tasks/:id
func getTaskRoute(c echo.Context) error {
	id := c.Param("id")

	// Validate ID
	taskID, err := validateIDParam(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_ID",
			Message: "Invalid task ID",
			Details: err.Error(),
		})
	}

	// Call handler
	task, err := fetchTaskByID(taskID)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Code: "NOT_FOUND",
				Message: "Task not found",
				Details: "The requested task does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to fetch task",
			Details: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, task)
}

// updateTaskRoute handles PUT /api/v1/tasks/:id
func updateTaskRoute(c echo.Context) error {
	id := c.Param("id")

	// Validate ID
	taskID, err := validateIDParam(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_ID",
			Message: "Invalid task ID",
			Details: err.Error(),
		})
	}

	// Check if task exists
	_, err = fetchTaskByID(taskID)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Code: "NOT_FOUND",
				Message: "Task not found",
				Details: "The requested task does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to verify task",
			Details: err.Error(),
		})
	}

	// Bind request
	req := new(UpdateTaskRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	// Validate update request
	if validationErrors := validateUpdateTaskRequest(req); len(validationErrors) > 0 {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "VALIDATION_ERROR",
			Message: "Validation failed",
			Details: validationErrors,
		})
	}

	// Sanitize input
	if req.Title != "" {
		req.Title = sanitizeString(req.Title)
	}
	if req.Description != "" {
		req.Description = sanitizeString(req.Description)
	}
	if req.Status != "" {
		req.Status = sanitizeString(req.Status)
	}

	// Call handler
	task, err := updateTask(taskID, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to update task",
			Details: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, task)
}

// deleteTaskRoute handles DELETE /api/v1/tasks/:id
func deleteTaskRoute(c echo.Context) error {
	id := c.Param("id")

	// Validate ID
	taskID, err := validateIDParam(id)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_ID",
			Message: "Invalid task ID",
			Details: err.Error(),
		})
	}

	// Check if task exists
	_, err = fetchTaskByID(taskID)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return c.JSON(http.StatusNotFound, ErrorResponse{
				Code: "NOT_FOUND",
				Message: "Task not found",
				Details: "The requested task does not exist",
			})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to verify task",
			Details: err.Error(),
		})
	}

	// Call handler
	if err := deleteTask(taskID); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Failed to delete task",
			Details: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Task deleted successfully",
		"id": taskID,
	})
}

// bulkDeleteTasksRoute handles POST /api/v1/tasks/bulk/delete
func bulkDeleteTasksRoute(c echo.Context) error {
	req := new(BulkDeleteRequest)

	// Bind request
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "INVALID_REQUEST",
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	// Validate IDs
	if len(req.IDs) == 0 {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "VALIDATION_ERROR",
			Message: "At least one ID is required",
			Details: "ids array cannot be empty",
		})
	}

	if len(req.IDs) > 100 {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Code: "VALIDATION_ERROR",
			Message: "Too many IDs",
			Details: "Maximum 100 IDs allowed per request",
		})
	}

	// Call handler
	deleted, failed, err := bulkDeleteTasks(req.IDs)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code: "DATABASE_ERROR",
			Message: "Bulk delete operation failed",
			Details: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"deleted": deleted,
		"failed": failed,
		"total": len(req.IDs),
	})
}

// ============ API Documentation ============

// apiDocsHandler returns API documentation
func apiDocsHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"title": "Tasks API",
		"version": "1.0.0",
		"description": "RESTful API for managing tasks",
		"baseUrl": "/api/v1",
		"endpoints": map[string]interface{}{
			"tasks": map[string]interface{}{
				"POST": map[string]string{
					"description": "Create a new task",
					"path": "/tasks",
				},
				"GET": map[string]string{
					"description": "List all tasks with filtering and pagination",
					"path": "/tasks",
					"queryParams": "page, limit, status, sort_by, order",
				},
				"GET_BY_ID": map[string]string{
					"description": "Get a specific task",
					"path": "/tasks/:id",
				},
				"PUT": map[string]string{
					"description": "Update a task",
					"path": "/tasks/:id",
				},
				"DELETE": map[string]string{
					"description": "Delete a task",
					"path": "/tasks/:id",
				},
			},
		},
	})
}

// ============ Error Handlers ============

// notFoundHandler handles 404 errors
func notFoundHandler(c echo.Context) error {
	return c.JSON(http.StatusNotFound, ErrorResponse{
		Code: "NOT_FOUND",
		Message: "Endpoint not found",
		Details: "The requested endpoint does not exist",
	})
}

// customErrorHandler handles all errors
func customErrorHandler(err error, c echo.Context) {
	code := http.StatusInternalServerError
	message := "Internal server error"
	details := ""

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = he.Message.(string)
	}

	c.JSON(code, ErrorResponse{
		Code: getErrorCode(code),
		Message: message,
		Details: details,
	})
}

// ============ Helper Functions ============

// getErrorCode maps HTTP status codes to error codes
func getErrorCode(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusInternalServerError:
		return "INTERNAL_SERVER_ERROR"
	case http.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		return "UNKNOWN_ERROR"
	}
}
