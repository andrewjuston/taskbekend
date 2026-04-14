# Tasks API - Complete Route Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Table of Contents
1. [Health Check Endpoints](#health-check-endpoints)
2. [Task CRUD Operations](#task-crud-operations)
3. [Advanced Features](#advanced-features)
4. [Error Codes](#error-codes)
5. [Request/Response Examples](#requestresponse-examples)

---

## Health Check Endpoints

### 1. Health Check
**GET** `/health`

Returns basic health status.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Status Code:** 200 OK

---

### 2. Detailed Status
**GET** `/status`

Returns detailed system status including database connection.

**Response:**
```json
{
  "status": "ok",
  "database": "connected",
  "timestamp": "2024-01-15T10:30:00Z",
  "version": "1.0.0"
}
```

**Status Code:** 200 OK

---

## Task CRUD Operations

### 1. Create Task
**POST** `/api/v1/tasks`

Creates a new task.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "task_title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "status": "pending",
  "due_date": "2024-12-25"
}
```

**Required Fields:**
- `task_title` (string, 1-500 characters)

**Optional Fields:**
- `description` (string, max 5000 characters)
- `status` (string: pending, in_progress, completed, cancelled)
- `due_date` (date: YYYY-MM-DD, must not be in past)

**Response (201 Created):**
```json
{
  "id": 1,
  "task_title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "status": "pending",
  "due_date": "2024-12-25",
  "date_created": "2024-01-15T10:30:00Z",
  "date_updated": "2024-01-15T10:30:00Z"
}
```

**Error Responses:**
- 400 Bad Request - Invalid input
- 500 Internal Server Error - Database error

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "task_title": "Complete project",
    "description": "Finish the Go API",
    "status": "in_progress",
    "due_date": "2024-12-31"
  }'
```

---

### 2. Get All Tasks (with Filters)
**GET** `/api/v1/tasks`

Retrieves all tasks with pagination and optional filtering.

**Query Parameters:**
- `page` (integer, default: 1) - Page number
- `limit` (integer, default: 20, max: 100) - Items per page
- `status` (string) - Filter by status
- `sort_by` (string) - Sort field (task_title, due_date, date_created, date_updated, status)
- `order` (string) - Sort order (ASC, DESC, default: DESC)

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": 1,
      "task_title": "Buy groceries",
      "description": "Milk, eggs, bread",
      "status": "pending",
      "due_date": "2024-12-25",
      "date_created": "2024-01-15T10:30:00Z",
      "date_updated": "2024-01-15T10:30:00Z"
    },
    {
      "id": 2,
      "task_title": "Complete project",
      "description": "Finish the Go API",
      "status": "in_progress",
      "due_date": "2024-12-31",
      "date_created": "2024-01-16T09:15:00Z",
      "date_updated": "2024-01-16T09:15:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 2,
    "pages": 1
  }
}
```

**Example Requests:**
```bash
# Get all tasks (default pagination)
curl http://localhost:8080/api/v1/tasks

# Get page 2 with 10 items per page
curl "http://localhost:8080/api/v1/tasks?page=2&limit=10"

# Filter by status
curl "http://localhost:8080/api/v1/tasks?status=in_progress"

# Sort by due date in ascending order
curl "http://localhost:8080/api/v1/tasks?sort_by=due_date&order=ASC"

# Combine filters
curl "http://localhost:8080/api/v1/tasks?page=1&limit=10&status=pending&sort_by=due_date"
```

---

### 3. Get Single Task
**GET** `/api/v1/tasks/:id`

Retrieves a specific task by ID.

**Path Parameters:**
- `id` (integer, required) - Task ID

**Response (200 OK):**
```json
{
  "id": 1,
  "task_title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "status": "pending",
  "due_date": "2024-12-25",
  "date_created": "2024-01-15T10:30:00Z",
  "date_updated": "2024-01-15T10:30:00Z"
}
```

**Error Responses:**
- 400 Bad Request - Invalid ID
- 404 Not Found - Task doesn't exist
- 500 Internal Server Error - Database error

**Example:**
```bash
curl http://localhost:8080/api/v1/tasks/1
```

---

### 4. Update Task
**PUT** `/api/v1/tasks/:id`

Updates an existing task. Only provided fields are updated.

**Path Parameters:**
- `id` (integer, required) - Task ID

**Request Body (all fields optional):**
```json
{
  "task_title": "Buy groceries and cook dinner",
  "status": "in_progress",
  "due_date": "2024-12-26"
}
```

**Validation Rules:**
- `task_title` - Must be 1-500 characters if provided
- `description` - Max 5000 characters
- `status` - Must be one of: pending, in_progress, completed, cancelled
- `due_date` - Must not be in past, YYYY-MM-DD format
- At least one field must be provided

**Response (200 OK):**
```json
{
  "id": 1,
  "task_title": "Buy groceries and cook dinner",
  "description": "Milk, eggs, bread",
  "status": "in_progress",
  "due_date": "2024-12-26",
  "date_created": "2024-01-15T10:30:00Z",
  "date_updated": "2024-01-15T11:45:00Z"
}
```

**Error Responses:**
- 400 Bad Request - Invalid input or no fields provided
- 404 Not Found - Task doesn't exist
- 500 Internal Server Error - Database error

**Example:**
```bash
# Update status only
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'

# Update multiple fields
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "task_title": "Updated title",
    "description": "Updated description",
    "due_date": "2024-12-28"
  }'
```

---

### 5. Delete Task
**DELETE** `/api/v1/tasks/:id`

Deletes a specific task.

**Path Parameters:**
- `id` (integer, required) - Task ID

**Response (200 OK):**
```json
{
  "message": "Task deleted successfully",
  "id": 1
}
```

**Error Responses:**
- 400 Bad Request - Invalid ID
- 404 Not Found - Task doesn't exist
- 500 Internal Server Error - Database error

**Example:**
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

---

## Advanced Features

### 1. Bulk Delete Tasks
**POST** `/api/v1/tasks/bulk/delete`

Deletes multiple tasks in a single operation.

**Request Body:**
```json
{
  "ids": [1, 2, 3, 4, 5]
}
```

**Constraints:**
- Minimum 1 ID required
- Maximum 100 IDs per request

**Response (200 OK):**
```json
{
  "deleted": 5,
  "failed": {},
  "total": 5
}
```

**Response with Failures:**
```json
{
  "deleted": 4,
  "failed": {
    "999": "Task not found"
  },
  "total": 5
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/tasks/bulk/delete \
  -H "Content-Type: application/json" \
  -d '{"ids": [1, 2, 3]}'
```

---

### 2. API Documentation
**GET** `/api/docs`

Returns API documentation in JSON format.

**Response:**
```json
{
  "title": "Tasks API",
  "version": "1.0.0",
  "description": "RESTful API for managing tasks",
  "baseUrl": "/api/v1",
  "endpoints": {
    "tasks": {
      "POST": {
        "description": "Create a new task",
        "path": "/tasks"
      },
      "GET": {
        "description": "List all tasks with filtering and pagination",
        "path": "/tasks",
        "queryParams": "page, limit, status, sort_by, order"
      }
    }
  }
}
```

---

## Error Codes

### Standard Error Response
```json
{
  "code": "ERROR_CODE",
  "message": "Human readable message",
  "details": {}
}
```

### Error Codes Reference

| Code | Status | Meaning |
|------|--------|---------|
| INVALID_REQUEST | 400 | Malformed request |
| VALIDATION_ERROR | 400 | Input validation failed |
| INVALID_ID | 400 | Invalid ID format |
| INVALID_PAGINATION | 400 | Invalid pagination parameters |
| INVALID_CONTENT_TYPE | 400 | Wrong Content-Type header |
| NOT_FOUND | 404 | Resource not found |
| DATABASE_ERROR | 500 | Database operation failed |
| INTERNAL_SERVER_ERROR | 500 | Server error |

---

## Request/Response Examples

### Complete Workflow Example

#### 1. Create a task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "task_title": "Build API",
    "description": "Complete REST API for tasks",
    "status": "in_progress",
    "due_date": "2024-12-31"
  }'
```

Response:
```json
{
  "id": 1,
  "task_title": "Build API",
  "description": "Complete REST API for tasks",
  "status": "in_progress",
  "due_date": "2024-12-31",
  "date_created": "2024-01-15T10:30:00Z",
  "date_updated": "2024-01-15T10:30:00Z"
}
```

#### 2. Retrieve the task
```bash
curl http://localhost:8080/api/v1/tasks/1
```

#### 3. Update the task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed",
    "description": "Complete REST API for tasks with full CRUD"
  }'
```

#### 4. Delete the task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

---

## Best Practices

1. **Always include Content-Type header** for POST/PUT requests
2. **Use pagination** for large datasets
3. **Handle error responses** appropriately in your client
4. **Validate input** before sending to API
5. **Use proper HTTP methods** - GET for retrieval, POST for creation, PUT for updates, DELETE for deletion
6. **Include Request ID** in logs for debugging (X-Request-ID header)

---

## Rate Limiting

The API includes built-in rate limiting. If you exceed the rate limit, you'll receive:

```
429 Too Many Requests
```

---

## CORS Configuration

The API is configured to accept requests from all origins:
- Allowed Methods: GET, POST, PUT, DELETE, OPTIONS
- Allowed Headers: Content-Type, Authorization

---

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK - Request successful |
| 201 | Created - Resource created |
| 400 | Bad Request - Invalid input |
| 404 | Not Found - Resource not found |
| 500 | Server Error - Internal error |

---

## Notes

- Timestamps are returned in ISO 8601 format (UTC)
- Date fields use YYYY-MM-DD format
- All string inputs are trimmed and sanitized
- Database operations are atomic (all-or-nothing)
- Request IDs are generated for tracking purposes
