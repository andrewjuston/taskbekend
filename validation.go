package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ============ Error Response Structure ============

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// ============ Request Structures ============

// BulkDeleteRequest represents bulk delete operation
type BulkDeleteRequest struct {
	IDs []int `json:"ids"`
}

// ============ Validation Functions ============

// validateIDParam validates and converts ID parameter from string to int
func validateIDParam(idStr string) (int, error) {
	if idStr == "" {
		return 0, fmt.Errorf("ID cannot be empty")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, fmt.Errorf("ID must be a valid integer")
	}

	if id <= 0 {
		return 0, fmt.Errorf("ID must be greater than 0")
	}

	return id, nil
}

// validateCreateTaskRequest validates the create task request
func validateCreateTaskRequest(req *CreateTaskRequest) map[string]string {
	errors := make(map[string]string)

	// Validate title
	if req.Title == "" {
		errors["title"] = "Title is required"
	} else if len(req.Title) < 1 {
		errors["title"] = "Title must not be empty"
	} else if len(req.Title) > 500 {
		errors["title"] = "Title must not exceed 500 characters"
	}

	// Validate description
	if len(req.Description) > 5000 {
		errors["description"] = "Description must not exceed 5000 characters"
	}

	// Validate status
	if req.Status != "" && !isValidStatus(req.Status) {
		errors["status"] = "Invalid status. Must be one of: pending, in_progress, completed, cancelled"
	}

	// Validate due_date
	if req.DueDate != nil {
		if err := validateDueDate(req.DueDate); err != nil {
			errors["due_date"] = err.Error()
		}
	}

	return errors
}

// validateUpdateTaskRequest validates the update task request
func validateUpdateTaskRequest(req *UpdateTaskRequest) map[string]string {
	errors := make(map[string]string)

	// Check if at least one field is provided
	if req.Title == "" && req.Description == "" && req.Status == "" && req.DueDate == nil {
		errors["general"] = "At least one field must be provided for update"
	}

	// Validate title if provided
	if req.Title != "" {
		if len(req.Title) < 1 {
			errors["title"] = "Task title must not be empty"
		} else if len(req.Title) > 500 {
			errors["title"] = "Task title must not exceed 500 characters"
		}
	}

	// Validate description if provided
	if req.Description != "" && len(req.Description) > 5000 {
		errors["description"] = "Description must not exceed 5000 characters"
	}

	// Validate status if provided
	if req.Status != "" && !isValidStatus(req.Status) {
		errors["status"] = "Invalid status. Must be one of: pending, in_progress, completed, cancelled"
	}

	// Validate due_date if provided
	if req.DueDate != nil {
		if err := validateDueDate(req.DueDate); err != nil {
			errors["due_date"] = err.Error()
		}
	}

	return errors
}

// validatePaginationParams validates pagination parameters
func validatePaginationParams(pageStr, limitStr string) (int, int, error) {
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return 0, 0, fmt.Errorf("page must be a positive integer")
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		return 0, 0, fmt.Errorf("limit must be a positive integer")
	}

	// Set maximum limit
	maxLimit := 100
	if limit > maxLimit {
		limit = maxLimit
	}

	return page, limit, nil
}

// validateDueDate validates the due date
func validateDueDate(dueDate *time.Time) error {
	if dueDate == nil {
		return nil
	}

	// Check if due date is not in the past
	now := time.Now()
	if dueDate.Before(now) {
		return fmt.Errorf("due date cannot be in the past")
	}

	// Check if due date is not too far in the future
	maxDate := now.AddDate(10, 0, 0) // 10 years from now
	if dueDate.After(maxDate) {
		return fmt.Errorf("due date cannot be more than 10 years in the future")
	}

	return nil
}

// isValidStatus validates if the status is one of the allowed values
func isValidStatus(status string) bool {
	validStatuses := []string{"pending", "in_progress", "completed", "cancelled"}

	for _, validStatus := range validStatuses {
		if strings.ToLower(status) == validStatus {
			return true
		}
	}

	return false
}

// validateSortBy validates the sort_by parameter
func validateSortBy(sortBy string) bool {
	if sortBy == "" {
		return true // Default sort is allowed
	}

	validSortBy := []string{"title", "due_date", "date_created", "date_updated", "status"}

	for _, valid := range validSortBy {
		if sortBy == valid {
			return true
		}
	}

	return false
}

// validateSortOrder validates the sort order parameter
func validateSortOrder(order string) bool {
	if order == "" {
		return true // Default order is allowed
	}

	validOrders := []string{"ASC", "DESC"}

	for _, valid := range validOrders {
		if strings.ToUpper(order) == valid {
			return true
		}
	}

	return false
}

// ============ Input Sanitization ============

// sanitizeTaskTitle sanitizes task title input
func sanitizeTaskTitle(title string) string {
	// Trim whitespace
	title = strings.TrimSpace(title)

	// Remove excessive whitespace
	title = strings.Join(strings.Fields(title), " ")

	return title
}

// sanitizeDescription sanitizes description input
func sanitizeDescription(description string) string {
	// Trim whitespace
	description = strings.TrimSpace(description)

	return description
}

// sanitizeStatusInput sanitizes status input
func sanitizeStatusInput(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

// ============ Data Validation Helpers ============

// isEmptyRequest checks if all fields in UpdateTaskRequest are empty
func isEmptyRequest(req *UpdateTaskRequest) bool {
	return req.Title == "" &&
		req.Description == "" &&
		req.Status == "" &&
		req.DueDate == nil
}

// validateBatchSize validates batch operation size
func validateBatchSize(size int, maxSize int) error {
	if size == 0 {
		return fmt.Errorf("batch size cannot be 0")
	}

	if size > maxSize {
		return fmt.Errorf("batch size exceeds maximum allowed size of %d", maxSize)
	}

	return nil
}

// ============ Type Conversion Helpers ============

// stringToDate converts string to time.Time pointer
func stringToDate(dateStr string) (*time.Time, error) {
	if dateStr == "" {
		return nil, nil
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid date format. Use YYYY-MM-DD")
	}

	return &date, nil
}

// timeToDateString converts time.Time to date string format
func timeToDateString(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.Format("2006-01-02")
}
