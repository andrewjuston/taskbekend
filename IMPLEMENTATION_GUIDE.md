# Tasks API - Complete Implementation Guide

## Project Structure

```
tasks-api/
├── main.go                      # Application entry point, database setup
├── routes.go                    # Route definitions and HTTP handlers
├── handlers.go                  # Original CRUD handler functions
├── handlers_advanced.go         # Advanced features (filtering, pagination, bulk ops)
├── middleware.go                # Custom middleware and request processing
├── validation.go                # Input validation and sanitization
├── go.mod                       # Go module dependencies
├── go.sum                       # Dependency checksums (generated)
├── README.md                    # Setup instructions
├── API_DOCUMENTATION.md         # Complete API reference
├── requests.http                # Test requests file
└── create_tasks_table.sql       # Database schema
```

## Files Overview

### 1. main.go
**Purpose:** Application entry point and database initialization

**Key Components:**
- Database connection configuration
- Echo server initialization
- Route registration
- Validator setup

**Connection String Format:**
```
user=username password=password dbname=dbname sslmode=disable host=localhost port=5432
```

### 2. routes.go
**Purpose:** Centralized route definitions and HTTP handlers

**Key Functions:**
- `InitializeRoutes()` - Setup all routes with middleware
- `createTaskRoute()` - POST /api/v1/tasks
- `listTasksRoute()` - GET /api/v1/tasks
- `getTaskRoute()` - GET /api/v1/tasks/:id
- `updateTaskRoute()` - PUT /api/v1/tasks/:id
- `deleteTaskRoute()` - DELETE /api/v1/tasks/:id
- `bulkDeleteTasksRoute()` - POST /api/v1/tasks/bulk/delete
- `healthCheck()` - GET /health
- `statusCheck()` - GET /status
- `apiDocsHandler()` - GET /api/docs
- `customErrorHandler()` - Global error handler

**Features:**
- Input validation and sanitization
- Proper HTTP status codes
- Standardized error responses
- Request validation middleware

### 3. handlers.go
**Purpose:** Core business logic for CRUD operations

**Functions:**
- `addTask()` - Create new task
- `fetchTaskByID()` - Retrieve single task
- `deleteTask()` - Delete task
- Original CRUD implementations

### 4. handlers_advanced.go
**Purpose:** Advanced features and complex operations

**Key Functions:**
- `getAllTasksWithFilters()` - Filtered, paginated task listing
- `updateTask()` - Selective field updates
- `bulkDeleteTasks()` - Atomic bulk deletion
- `bulkCreateTasks()` - Atomic bulk creation
- `searchTasks()` - Full-text search
- `getTasksByStatus()` - Status-based filtering
- `getOverdueTasks()` - Find overdue tasks
- `getTasksCreatedBetween()` - Date range filtering

**Features:**
- Atomic transactions
- Advanced filtering
- Pagination support
- Batch operations

### 5. middleware.go
**Purpose:** Custom middleware and request processing

**Middleware Functions:**
- `requestValidationMiddleware()` - Validate incoming requests
- `LoggingMiddleware()` - Request/response logging
- `AuthMiddleware()` - Authentication (template)
- `RateLimitMiddleware()` - Rate limiting

**Helper Functions:**
- `generateRequestID()` - Unique request ID generation
- `sanitizeString()` - Input sanitization
- `getCurrentTimestamp()` - ISO 8601 timestamp

### 6. validation.go
**Purpose:** Input validation and sanitization

**Validation Functions:**
- `validateIDParam()` - Validate ID parameter
- `validateCreateTaskRequest()` - Validate create request
- `validateUpdateTaskRequest()` - Validate update request
- `validatePaginationParams()` - Validate pagination
- `validateDueDate()` - Validate due date
- `isValidStatus()` - Check valid status values
- `validateSortBy()` - Validate sort field
- `validateSortOrder()` - Validate sort order

**Sanitization Functions:**
- `sanitizeTaskTitle()` - Title sanitization
- `sanitizeDescription()` - Description sanitization
- `sanitizeStatusInput()` - Status sanitization

**Data Helpers:**
- `stringToDate()` - Convert string to date
- `timeToDateString()` - Convert date to string
- `validateBatchSize()` - Batch operation validation

### 7. go.mod
**Purpose:** Project dependencies

**Key Dependencies:**
- `github.com/labstack/echo/v4` - Web framework
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/go-playground/validator` - Input validation

## Installation & Setup

### Prerequisites
```bash
# Check Go version (1.21 or higher)
go version

# Install PostgreSQL (if not already installed)
# macOS: brew install postgresql
# Ubuntu: sudo apt-get install postgresql
# Windows: Download from postgresql.org
```

### Step 1: Clone/Create Project
```bash
mkdir tasks-api
cd tasks-api
```

### Step 2: Initialize Go Module
```bash
go mod init tasks-api
```

### Step 3: Download Dependencies
```bash
go mod download
```

### Step 4: Create Database
```bash
# Start PostgreSQL service
# macOS: brew services start postgresql
# Ubuntu: sudo systemctl start postgresql
# Windows: Start PostgreSQL service

# Create database
createdb tasks

# Create table
psql -d tasks -f create_tasks_table.sql
```

### Step 5: Configure Database Connection
Edit `main.go` and update the connection string:

```go
connStr := "user=YOUR_USERNAME password=YOUR_PASSWORD dbname=tasks sslmode=disable host=localhost port=5432"
```

### Step 6: Run Application
```bash
go run main.go handlers.go handlers_advanced.go routes.go middleware.go validation.go
```

Or use:
```bash
go run .
```

## Building for Production

### Build Executable
```bash
# Build binary
go build -o tasks-api

# Run binary
./tasks-api
```

### Build with Flags
```bash
# Optimize for size
go build -ldflags "-s -w" -o tasks-api

# Include version info
go build -ldflags "-X main.version=1.0.0" -o tasks-api
```

## Environment Configuration

Create a `.env` file (optional):

```bash
# Database
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=tasks
DB_HOST=localhost
DB_PORT=5432
DB_SSL_MODE=disable

# Server
PORT=8080
ENV=development

# JWT (if using authentication)
JWT_SECRET=your-secret-key
```

Update `main.go` to load from environment:

```go
import "os"

connStr := fmt.Sprintf(
    "user=%s password=%s dbname=%s sslmode=%s host=%s port=%s",
    os.Getenv("DB_USER"),
    os.Getenv("DB_PASSWORD"),
    os.Getenv("DB_NAME"),
    os.Getenv("DB_SSL_MODE"),
    os.Getenv("DB_HOST"),
    os.Getenv("DB_PORT"),
)
```

## Testing the API

### Using cURL
```bash
# Create task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Test task"}'

# Get all tasks
curl http://localhost:8080/api/v1/tasks

# Get single task
curl http://localhost:8080/api/v1/tasks/1

# Update task
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'

# Delete task
curl -X DELETE http://localhost:8080/api/v1/tasks/1
```

### Using requests.http
Install REST Client extension in VS Code and open `requests.http` file.

### Using Postman
Import the requests.http file or create collections manually.

## API Routes Summary

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/status` | Detailed status |
| GET | `/api/docs` | API documentation |
| POST | `/api/v1/tasks` | Create task |
| GET | `/api/v1/tasks` | List tasks (paginated) |
| GET | `/api/v1/tasks/:id` | Get single task |
| PUT | `/api/v1/tasks/:id` | Update task |
| DELETE | `/api/v1/tasks/:id` | Delete task |
| POST | `/api/v1/tasks/bulk/delete` | Bulk delete |

## Extending the Project

### Add Authentication
1. Implement JWT validation in `AuthMiddleware()`
2. Apply middleware to protected routes
3. Update route initialization

### Add Database Migrations
```bash
go get -u github.com/golang-migrate/migrate/v4/cmd/migrate
```

### Add Tests
```bash
# Create test file
touch handlers_test.go

# Run tests
go test ./...
```

### Add Logging Framework
```bash
go get -u go.uber.org/zap
```

## Troubleshooting

### Database Connection Error
```
Failed to connect to database
```

**Solution:**
- Check PostgreSQL is running
- Verify connection string in main.go
- Check database exists: `psql -l | grep tasks`

### Port Already in Use
```
listen tcp :8080: bind: address already in use
```

**Solution:**
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>

# Or change port in main.go
e.Start(":8081")
```

### Database Table Not Found
```
relation "tasks" does not exist
```

**Solution:**
```bash
# Run schema creation
psql -d tasks -f create_tasks_table.sql

# Verify table exists
psql -d tasks -c "\dt"
```

### Import Errors
```bash
# Update dependencies
go mod tidy

# Clean module cache
go clean -modcache

# Download fresh
go mod download
```

## Performance Optimization

### Database Connection Pooling
```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### Add Indexing
```sql
CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_date ON tasks(due_date);
CREATE INDEX idx_tasks_date_created ON tasks(date_created DESC);
```

### Implement Caching
Consider adding Redis for frequently accessed data.

## Security Checklist

- [ ] Implement authentication (JWT)
- [ ] Add rate limiting
- [ ] Input validation and sanitization
- [ ] HTTPS/TLS in production
- [ ] SQL injection prevention (parameterized queries)
- [ ] XSS protection
- [ ] CORS configuration
- [ ] Request logging
- [ ] Error message sanitization

## Next Steps

1. Add comprehensive error handling
2. Implement authentication/authorization
3. Add request logging and monitoring
4. Set up CI/CD pipeline
5. Add API versioning strategy
6. Create API client libraries
7. Add API rate limiting
8. Implement webhook notifications
9. Add search functionality
10. Set up database backups

## Documentation

- `README.md` - Setup and quick start
- `API_DOCUMENTATION.md` - Complete API reference
- `requests.http` - Test requests
- Code comments - Implementation details

## Support

For issues or questions:
1. Check API_DOCUMENTATION.md
2. Review error codes and messages
3. Check database connection
4. Review application logs
5. Run health check endpoint

---

**Version:** 1.0.0  
**Last Updated:** 2024-01-15
