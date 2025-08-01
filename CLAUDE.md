# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based RESTful task manager API built for educational purposes. The API uses the Echo web framework for modern, scalable HTTP handling. It implements basic CRUD operations with an in-memory data store and focuses on learning Go fundamentals, Echo framework patterns, and JSON processing.

**Project Documentation:**
- Main Documentation: `README.md` (public-facing project overview and setup instructions)
- Requirements: `.kiro/specs/task-manager-api/requirements.md`
- Design: `.kiro/specs/task-manager-api/design.md`
- Implementation Tasks: `.kiro/specs/task-manager-api/tasks.md`

**Important:** When making significant architectural changes, new features, or updates to development processes, ensure the `README.md` is updated to reflect these changes. The README serves as the primary documentation for developers and showcases the project's engineering excellence.

## Development Commands

This project uses **Make** for standardized development workflows (industry standard):

### Primary Development Commands
```bash
# Setup and Development
make setup                             # Setup development environment
make dev                               # Start development server with hot reload (uses Air)
make run                               # Run server without hot reload

# Testing
make test                              # Run all tests
make test-race                         # Run tests with race detection
make test-coverage                     # Generate coverage report
make test-watch                        # Run tests in watch mode

# Code Quality
make check                             # Run all quality checks (fmt + vet + test)
make fmt                               # Format Go code
make vet                               # Run static analysis

# Building
make build                             # Production build (Linux/AMD64)
make build-local                       # Local build
make prod-build                        # Full production pipeline

# Utilities
make clean                             # Clean build artifacts
make help                              # Show all available commands
```

### Legacy Go Commands (still work)
```bash
go run main.go                         # Direct run
go test ./...                          # Direct test
go build -o bin/task-manager-api       # Direct build
go fmt ./...                           # Format code
go vet ./...                           # Static analysis
```

### Hot Reload Setup
The project uses **Air** for hot reload during development:
- Configuration: `.air.toml` (main app) and `.air-test.toml` (tests)
- Automatic installation via `make install-tools`
- Watches `.go` files for changes and rebuilds automatically

## Architecture

The application follows a three-layer architecture:

1. **HTTP Layer**: Handles HTTP requests, routing, and response formatting (`handlers/`)
2. **Service Layer**: Contains business logic and validation (`service/`)  
3. **Data Layer**: Manages in-memory storage and data operations (`repository/`)

**Data Flow**: HTTP Requests → Router → Handlers → Service → Repository → In-Memory Store

## Project Structure

Based on the design specification, the expected structure is:

```
task-manager-api/
├── main.go                    # Entry point with Echo server setup
├── models/
│   └── task.go               # Task struct and related models
├── repository/
│   └── task_repository.go    # Data access layer with in-memory storage
├── service/
│   └── task_service.go       # Business logic and validation
├── handlers/
│   └── task_handler.go       # HTTP request/response handling
├── errors/
│   └── errors.go             # Centralized error handling and constructors
└── utils/
    └── response.go           # Response utilities
```

## Key Implementation Details

### Task Model
- Uses UUID strings for unique task IDs
- Includes JSON tags for proper serialization
- Automatic timestamp management (CreatedAt, UpdatedAt)
- Title is required (1-200 characters), Description is optional (max 1000 characters)

### Concurrency Safety
- Repository uses `sync.RWMutex` for thread-safe operations
- Read operations use `RLock()`, write operations use `Lock()`
- UUID generation uses `crypto/rand` for thread safety

### API Endpoints
- `GET /health` - Health check with JSON response
- `POST /tasks` - Create new task (returns 201)
- `GET /tasks` - List all tasks (returns 200 with array)
- `GET /tasks/:id` - Get specific task (returns 200 or 404)
- `PUT /tasks/:id` - Update task (returns 200 or 404)
- `DELETE /tasks/:id` - Delete task (returns 204 or 404)

### Error Handling
- **Centralized Error Handler**: Uses Echo's `HTTPErrorHandler` for consistent error responses
- **Standard JSON Format**: `{"error": "type", "message": "description"}`
- **Proper HTTP Status Codes**: 200, 201, 204, 400, 401, 403, 404, 405, 409, 422, 500
- **Predefined Error Constructors**: `errors.NewValidationError()`, `errors.NewNotFoundError()`, etc.
- **Echo Integration**: Leverages `echo.HTTPError` for seamless error propagation
- **Automatic Logging**: All errors are logged using Echo's built-in logger

### Testing Strategy
- Unit tests for each layer (repository, service, handlers)
- Integration tests for complete HTTP workflows
- Concurrent access testing for thread safety
- Test file naming: `*_test.go` alongside source files

## Dependencies

The project uses Echo framework and Go standard library packages:
- `github.com/labstack/echo/v4` - High performance HTTP web framework
- `github.com/labstack/echo/v4/middleware` - Built-in middleware (CORS, Logger, Recovery)
- `sync` - Mutex for thread safety
- `time` - Timestamp handling
- `crypto/rand` - UUID generation
- `strings` - String manipulation and validation

## Development Notes

- This is an educational project focused on Go fundamentals with Echo framework
- Echo provides high-performance HTTP handling with built-in middleware
- **Centralized Error Handling**: Use `errors.NewXXXError()` constructors for consistent error responses
- Emphasize proper error handling and HTTP best practices
- In-memory storage provides O(1) access with concurrent safety
- All endpoints should return consistent JSON responses
- Use Echo's `c.JSON()` for responses and `c.Param()` for URL parameters

## Error Handling Usage

```go
// In handlers, use predefined error constructors
func GetTaskHandler(c echo.Context) error {
    id := c.Param("id")
    
    task, exists := service.GetTask(id)
    if !exists {
        return errors.NewNotFoundError("Task")
    }
    
    return c.JSON(http.StatusOK, task)
}

// Available error constructors:
// - errors.NewValidationError(message)
// - errors.NewNotFoundError(resource)
// - errors.NewBadRequestError(message)
// - errors.NewUnauthorizedError(message)
// - errors.NewConflictError(message)
// - errors.NewInternalError(message)
// - errors.NewMethodNotAllowedError()
```

## Workflow Procedures

- After completing each task, update `.kiro/specs/task-manager-api/tasks.md` by changing the task status from `[ ]` to `[x]` to mark it as completed and track progress.