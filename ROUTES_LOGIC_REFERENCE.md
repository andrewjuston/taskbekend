# Routes Logic - Quick Reference

## Request Flow Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         Incoming Request                         │
└────────────────────────────────┬────────────────────────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │  Request ID Middleware  │
                    │  (generateRequestID)    │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   CORS Middleware      │
                    │  (Allow all origins)   │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │  Logger Middleware     │
                    │  (Log request info)    │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   Error Recovery       │
                    │  (Recover from panic)  │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │ Route Matching          │
                    │ (Find handler)          │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │ Request Validation      │
                    │ (Content-Type check)   │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │  Specific Handler      │
                    │  (Execute logic)       │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │  Error Handling        │
                    │ (Custom error handler) │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │  Response Sent         │
                    │  (JSON response)       │
                    └────────────────────────┘
```

## Route Tree

```
/health                              (GET)
  └─ healthCheck()
     ├─ Check status
     └─ Return timestamp

/status                              (GET)
  └─ statusCheck()
     ├─ Check database connection
     └─ Return detailed status

/api/v1
  │
  └─/tasks                           (Collection routes)
      │
      ├─ POST                        (Create)
      │  └─ createTaskRoute()
      │     ├─ Bind request
      │     ├─ Validate fields
      │     ├─ Sanitize input
      │     ├─ Call addTask()
      │     └─ Return 201 Created
      │
      ├─ GET                         (List with filters)
      │  └─ listTasksRoute()
      │     ├─ Parse query params
      │     ├─ Validate pagination
      │     ├─ Call getAllTasksWithFilters()
      │     └─ Return paginated results
      │
      ├─ /:id                        (Individual resource routes)
      │  │
      │  ├─ GET                      (Retrieve)
      │  │  └─ getTaskRoute()
      │  │     ├─ Validate ID
      │  │     ├─ Check existence
      │  │     ├─ Call fetchTaskByID()
      │  │     └─ Return 200 OK
      │  │
      │  ├─ PUT                      (Update)
      │  │  └─ updateTaskRoute()
      │  │     ├─ Validate ID
      │  │     ├─ Bind request
      │  │     ├─ Validate fields
      │  │     ├─ Sanitize input
      │  │     ├─ Call updateTask()
      │  │     └─ Return 200 OK
      │  │
      │  └─ DELETE                   (Delete)
      │     └─ deleteTaskRoute()
      │        ├─ Validate ID
      │        ├─ Check existence
      │        ├─ Call deleteTask()
      │        └─ Return 200 OK
      │
      └─ /bulk/delete               (Bulk operations)
         └─ POST
            └─ bulkDeleteTasksRoute()
               ├─ Validate IDs array
               ├─ Check batch size
               ├─ Call bulkDeleteTasks()
               └─ Return results

/api/docs                            (GET)
  └─ apiDocsHandler()
     └─ Return API documentation
```

## Middleware Stack (Execution Order)

```
1. Logger Middleware (built-in Echo)
   └─ Logs: method, path, remote IP

2. Recover Middleware (built-in Echo)
   └─ Handles panic recovery

3. Request ID Middleware
   └─ Generates unique request ID
   └─ Adds to X-Request-ID header

4. CORS Middleware
   └─ Handles cross-origin requests
   └─ Allows: GET, POST, PUT, DELETE

5. Request Validation Middleware
   └─ For task routes only
   └─ Validates Content-Type
   └─ Validates HTTP method

6. Route Handler
   └─ Executes specific route logic

7. Custom Error Handler
   └─ Handles errors and exceptions
   └─ Returns standardized error response
```

## Validation Pipeline

### Create Task Request

```
POST /api/v1/tasks
├─ Bind JSON
├─ Content-Type validation
├─ Validate title
│  ├─ Required check
│  ├─ Length check (1-500)
│  └─ Empty check
├─ Validate description
│  └─ Length check (max 5000)
├─ Validate status
│  └─ Enum check (pending, in_progress, completed, cancelled)
├─ Validate due_date
│  ├─ Format check (YYYY-MM-DD)
│  ├─ Not in past check
│  └─ Not too far future check
├─ Sanitize strings
│  ├─ Trim whitespace
│  └─ Remove excessive spaces
└─ Database insert
```

### Update Task Request

```
PUT /api/v1/tasks/:id
├─ Validate ID
│  ├─ Is integer
│  └─ Greater than 0
├─ Check task existence
├─ Bind JSON
├─ Validate at least 1 field
├─ Conditional field validation
│  ├─ title (if provided)
│  ├─ description (if provided)
│  ├─ status (if provided)
│  └─ due_date (if provided)
├─ Sanitize strings
└─ Database update
```

### List Tasks Request

```
GET /api/v1/tasks?page=1&limit=20&status=pending&sort_by=due_date&order=DESC
├─ Parse query parameters
├─ Validate page (positive integer)
├─ Validate limit (positive integer, max 100)
├─ Validate sort_by (allowed fields)
├─ Validate order (ASC or DESC)
├─ Build WHERE clause (conditional)
├─ Count total records
├─ Calculate offset
├─ Execute paginated query
└─ Return results with pagination metadata
```

## Handler Responsibilities

### Route Layer (routes.go)
- Receive HTTP request
- Extract and validate path/query parameters
- Bind request body
- Call validation functions
- Handle errors and return appropriate responses
- Format successful responses

### Business Logic Layer (handlers.go & handlers_advanced.go)
- Execute core operations
- Perform database queries
- Manage transactions
- Return business objects (Task, []Task, etc.)
- Throw meaningful errors

### Middleware Layer (middleware.go)
- Pre-processing (logging, validation)
- Cross-cutting concerns
- Request transformation
- Error recovery

### Validation Layer (validation.go)
- Input validation rules
- Sanitization functions
- Type conversion helpers
- Error message generation

## Error Handling Flow

```
Error Occurs
    │
    ├─ Custom Error Handler (if Echo HTTPError)
    │  └─ Convert to ErrorResponse
    │     └─ Return JSON with code, message, details
    │
    └─ Handler Error Handling
       ├─ Database Error
       │  └─ Log error
       │  └─ Return 500 with DATABASE_ERROR code
       │
       ├─ Not Found Error
       │  └─ Return 404 with NOT_FOUND code
       │
       ├─ Validation Error
       │  └─ Return 400 with VALIDATION_ERROR code
       │  └─ Include validation details
       │
       └─ Request Error
          └─ Return 400 with INVALID_REQUEST code
```

## Database Transaction Flow

### Atomic Operations

```
BEGIN TRANSACTION
│
├─ Query 1
├─ Query 2
├─ Query 3
│
├─ On Error
│  └─ ROLLBACK (all changes undone)
│
└─ On Success
   └─ COMMIT (all changes saved)
```

### Used for:
- Bulk create operations
- Bulk delete operations
- Multi-step updates
- Ensures consistency

## Status Code Reference

```
Success Responses:
  ├─ 200 OK           (GET, PUT, DELETE successful)
  └─ 201 Created      (POST successful)

Client Error Responses:
  ├─ 400 Bad Request  (Invalid input)
  └─ 404 Not Found    (Resource doesn't exist)

Server Error Responses:
  └─ 500 Server Error (Database or system error)
```

## Input Sanitization Functions

```
sanitizeTaskTitle()
  └─ Trim whitespace
  └─ Remove excessive spaces

sanitizeDescription()
  └─ Trim whitespace

sanitizeStatusInput()
  └─ Convert to lowercase
  └─ Trim whitespace

sanitizeString()
  └─ General purpose sanitization
```

## Advanced Filtering

```
GET /api/v1/tasks?status=pending&sort_by=due_date&order=ASC&page=2&limit=20

Flow:
├─ Parse query params
├─ Build WHERE clause
│  └─ status = 'pending'
├─ Build ORDER BY clause
│  └─ due_date ASC
├─ Calculate LIMIT and OFFSET
│  └─ LIMIT 20 OFFSET 20
└─ Execute query
   └─ Return page 2 results
```

## Key Features Implemented

### ✅ Validation
- Required field checks
- Length constraints
- Format validation
- Enum validation
- Date validation

### ✅ Sanitization
- Whitespace trimming
- SQL injection prevention (parameterized queries)
- XSS prevention (no HTML tags stored)
- Input normalization

### ✅ Error Handling
- Consistent error response format
- Meaningful error codes
- Detailed error messages
- Graceful degradation

### ✅ Performance
- Database connection pooling
- Pagination support
- Efficient queries
- Transaction support

### ✅ Security
- Input validation
- CORS handling
- Request ID tracking
- Error message sanitization

### ✅ Best Practices
- RESTful API design
- Proper HTTP methods
- Standard status codes
- JSON request/response
- API versioning (/api/v1)
