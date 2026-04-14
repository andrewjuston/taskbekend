package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
)

// ============ CREATE Operations ============

// addTask creates a new task with validation
func addTask(req *CreateTaskRequest) (*Task, error) {
	// Validate input
	errors := validateCreateTaskRequest(req)
	if len(errors) > 0 {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	var taskID int
	err := db.QueryRow(
		`INSERT INTO tasks (title, description, status, due_date) 
		 VALUES ($1, $2, $3, $4) 
		 RETURNING id`,
		req.Title,
		req.Description,
		req.Status,
		req.DueDate,
	).Scan(&taskID)

	if err != nil {
		log.Printf("Error creating task: %v", err)
		return nil, fmt.Errorf("failed to create task")
	}

	// Fetch and return the created task
	return fetchTaskByID(taskID)
}

// ============ READ Operations ============

// fetchTaskByID retrieves a single task by ID
func fetchTaskByID(taskID int) (*Task, error) {
	var task Task
	err := db.QueryRow(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 WHERE id = $1`,
		taskID,
	).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.DueDate,
		&task.DateCreated,
		&task.DateUpdated,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		log.Printf("Error fetching task: %v", err)
		return nil, fmt.Errorf("failed to fetch task")
	}

	return &task, nil
}

// getAllTasksWithFilters retrieves all tasks with filtering and pagination
func getAllTasksWithFilters(page, limit int, status, sortBy, order string) ([]Task, int, error) {
	// Validate parameters
	if !validateSortBy(sortBy) {
		sortBy = "date_created"
	}

	if !validateSortOrder(order) {
		order = "DESC"
	}

	// Build WHERE clause
	whereClause := "WHERE 1=1"
	var args []interface{}

	if status != "" {
		whereClause += " AND status = $1"
		args = append(args, status)
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM tasks " + whereClause
	var total int
	err := db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		log.Printf("Error counting tasks: %v", err)
		return nil, 0, fmt.Errorf("failed to count tasks")
	}

	// Calculate offset
	offset := (page - 1) * limit

	// Build query
	query := fmt.Sprintf(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 %s 
		 ORDER BY %s %s 
		 LIMIT $%d OFFSET $%d`,
		whereClause,
		sortBy,
		order,
		len(args)+1,
		len(args)+2,
	)

	// Add pagination parameters
	args = append(args, limit, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Printf("Error querying tasks: %v", err)
		return nil, 0, fmt.Errorf("failed to fetch tasks")
	}
	defer rows.Close()

	tasks := make([]Task, 0, limit)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, 0, fmt.Errorf("failed to parse tasks")
		}

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Error iterating tasks: %v", err)
		return nil, 0, fmt.Errorf("error reading rows")
	}

	return tasks, total, nil
}

// ============ UPDATE Operations ============

// updateTask updates an existing task with selective field updates
func updateTask(taskID int, req *UpdateTaskRequest) (*Task, error) {
	// Validate input
	errors := validateUpdateTaskRequest(req)
	if len(errors) > 0 {
		return nil, fmt.Errorf("validation failed: %v", errors)
	}

	// Check if task exists
	_, err := fetchTaskByID(taskID)
	if err != nil {
		return nil, err
	}

	// Build dynamic update query based on provided fields
	query := `UPDATE tasks SET date_updated = CURRENT_TIMESTAMP`
	args := []interface{}{}
	argCount := 1

	if req.Title != "" {
		query += `, title = $` + fmt.Sprintf("%d", argCount)
		args = append(args, sanitizeTaskTitle(req.Title))
		argCount++
	}

	if req.Description != "" {
		query += `, description = $` + fmt.Sprintf("%d", argCount)
		args = append(args, sanitizeDescription(req.Description))
		argCount++
	}

	if req.Status != "" {
		query += `, status = $` + fmt.Sprintf("%d", argCount)
		args = append(args, sanitizeStatusInput(req.Status))
		argCount++
	}

	if req.DueDate != nil {
		query += `, due_date = $` + fmt.Sprintf("%d", argCount)
		args = append(args, req.DueDate)
		argCount++
	}

	query += ` WHERE id = $` + fmt.Sprintf("%d", argCount)
	args = append(args, taskID)

	_, err = db.Exec(query, args...)
	if err != nil {
		log.Printf("Error updating task: %v", err)
		return nil, fmt.Errorf("failed to update task")
	}

	// Fetch and return the updated task
	return fetchTaskByID(taskID)
}

// ============ DELETE Operations ============

// deleteTask deletes a single task by ID
func deleteTask(taskID int) error {
	// Check if task exists
	_, err := fetchTaskByID(taskID)
	if err != nil {
		return err
	}

	result, err := db.Exec(`DELETE FROM tasks WHERE id = $1`, taskID)
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		return fmt.Errorf("failed to delete task")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return fmt.Errorf("failed to delete task")
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// bulkDeleteTasks deletes multiple tasks by IDs
func bulkDeleteTasks(ids []int) (int, map[int]string, error) {
	// Validate batch size
	if err := validateBatchSize(len(ids), 100); err != nil {
		return 0, nil, err
	}

	deleted := 0
	failed := make(map[int]string)

	// Create a transaction for atomic deletion
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		return 0, nil, fmt.Errorf("failed to start transaction")
	}
	defer tx.Rollback()

	for _, id := range ids {
		// Verify task exists
		var exists bool
		err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM tasks WHERE id = $1)", id).Scan(&exists)
		if err != nil || !exists {
			failed[id] = "Task not found"
			continue
		}

		// Delete task
		result, err := tx.Exec("DELETE FROM tasks WHERE id = $1", id)
		if err != nil {
			failed[id] = fmt.Sprintf("Delete failed: %v", err)
			continue
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			failed[id] = fmt.Sprintf("Error: %v", err)
			continue
		}

		if rowsAffected > 0 {
			deleted++
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		return 0, nil, fmt.Errorf("failed to commit changes")
	}

	return deleted, failed, nil
}

// ============ Batch Operations ============

// bulkCreateTasks creates multiple tasks in a single operation
func bulkCreateTasks(requests []CreateTaskRequest) ([]Task, error) {
	// Validate batch size
	if err := validateBatchSize(len(requests), 50); err != nil {
		return nil, err
	}

	tasks := make([]Task, 0, len(requests))

	// Create a transaction for atomic creation
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		return nil, fmt.Errorf("failed to start transaction")
	}
	defer tx.Rollback()

	for _, req := range requests {
		// Validate each request
		errors := validateCreateTaskRequest(&req)
		if len(errors) > 0 {
			return nil, fmt.Errorf("validation failed for one of the tasks: %v", errors)
		}

		var taskID int
		err := tx.QueryRow(
			`INSERT INTO tasks (title, description, status, due_date) 
			 VALUES ($1, $2, $3, $4) 
			 RETURNING id`,
			req.Title,
			req.Description,
			req.Status,
			req.DueDate,
		).Scan(&taskID)

		if err != nil {
			log.Printf("Error creating task in bulk: %v", err)
			return nil, fmt.Errorf("failed to create task")
		}

		// Fetch the created task
		var task Task
		err = tx.QueryRow(
			`SELECT id, title, description, status, due_date, date_created, date_updated 
			 FROM tasks WHERE id = $1`,
			taskID,
		).Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error fetching created task: %v", err)
			return nil, fmt.Errorf("failed to fetch created task")
		}

		tasks = append(tasks, task)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Printf("Error committing transaction: %v", err)
		return nil, fmt.Errorf("failed to commit changes")
	}

	return tasks, nil
}

// ============ Search and Filter Operations ============

// searchTasks searches tasks by title and description
func searchTasks(keyword string, limit int) ([]Task, error) {
	// Sanitize search keyword
	keyword = strings.TrimSpace(keyword)
	if len(keyword) < 2 {
		return nil, fmt.Errorf("search keyword must be at least 2 characters")
	}

	// Limit keyword length
	if len(keyword) > 100 {
		keyword = keyword[:100]
	}

	searchKeyword := "%" + keyword + "%"

	rows, err := db.Query(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 WHERE title ILIKE $1 OR description ILIKE $2
		 ORDER BY date_created DESC
		 LIMIT $3`,
		searchKeyword,
		searchKeyword,
		limit,
	)

	if err != nil {
		log.Printf("Error searching tasks: %v", err)
		return nil, fmt.Errorf("failed to search tasks")
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, fmt.Errorf("failed to parse tasks")
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// getTasksByStatus retrieves tasks filtered by status
func getTasksByStatus(status string) ([]Task, error) {
	if !isValidStatus(status) {
		return nil, fmt.Errorf("invalid status: %s", status)
	}

	rows, err := db.Query(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 WHERE status = $1
		 ORDER BY date_created DESC`,
		status,
	)

	if err != nil {
		log.Printf("Error fetching tasks by status: %v", err)
		return nil, fmt.Errorf("failed to fetch tasks")
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, fmt.Errorf("failed to parse tasks")
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// getOverdueTasks retrieves tasks that are overdue
func getOverdueTasks() ([]Task, error) {
	rows, err := db.Query(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 WHERE due_date < CURRENT_DATE AND status != 'completed'
		 ORDER BY due_date ASC`,
	)

	if err != nil {
		log.Printf("Error fetching overdue tasks: %v", err)
		return nil, fmt.Errorf("failed to fetch overdue tasks")
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, fmt.Errorf("failed to parse tasks")
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// getTasksCreatedBetween retrieves tasks created within a date range
func getTasksCreatedBetween(startDate, endDate time.Time) ([]Task, error) {
	rows, err := db.Query(
		`SELECT id, title, description, status, due_date, date_created, date_updated 
		 FROM tasks 
		 WHERE date_created >= $1 AND date_created <= $2
		 ORDER BY date_created DESC`,
		startDate,
		endDate.AddDate(0, 0, 1), // Include the entire end day
	)

	if err != nil {
		log.Printf("Error fetching tasks by date range: %v", err)
		return nil, fmt.Errorf("failed to fetch tasks")
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.DateCreated,
			&task.DateUpdated,
		)

		if err != nil {
			log.Printf("Error scanning task: %v", err)
			return nil, fmt.Errorf("failed to parse tasks")
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}
