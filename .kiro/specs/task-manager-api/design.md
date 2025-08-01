# Design Document

## Overview

The task manager API will be implemented as a standalone Go HTTP server using only the standard library. The architecture follows RESTful principles with a clean separation of concerns through a layered approach: HTTP handlers, service layer, and data access layer. The in-memory storage will use Go's built-in data structures with proper synchronization for concurrent access.

## Architecture

The application follows a three-layer architecture:

1. **HTTP Layer**: Handles HTTP requests, routing, and response formatting
2. **Service Layer**: Contains business logic and validation
3. **Data Layer**: Manages in-memory storage and data operations

```
HTTP Requests → Router → Handlers → Service → Repository → In-Memory Store
```

## Components and Interfaces

### Task Model

```go
type Task struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Completed   bool      `json:"completed"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### Repository Interface

```go
type TaskRepository interface {
    Create(task *Task) error
    GetAll() ([]*Task, error)
    GetByID(id string) (*Task, error)
    Update(id string, task *Task) error
    Delete(id string) error
}
```

### Service Interface

```go
type TaskService interface {
    CreateTask(title, description string) (*Task, error)
    GetAllTasks() ([]*Task, error)
    GetTaskByID(id string) (*Task, error)
    UpdateTask(id string, title, description string, completed bool) (*Task, error)
    DeleteTask(id string) error
}
```

### HTTP Handler Structure

```go
type TaskHandler struct {
    service TaskService
}
```

## Data Models

### Task Structure

- **ID**: UUID string for unique identification
- **Title**: Required string field (1-200 characters)
- **Description**: Optional string field (max 1000 characters)
- **Completed**: Boolean status flag
- **CreatedAt**: Timestamp when task was created
- **UpdatedAt**: Timestamp when task was last modified

### Request/Response Models

```go
type CreateTaskRequest struct {
    Title       string `json:"title"`
    Description string `json:"description"`
}

type UpdateTaskRequest struct {
    Title       string `json:"title"`
    Description string `json:"description"`
    Completed   bool   `json:"completed"`
}

type HealthResponse struct {
    Status    string `json:"status"`
    Timestamp string `json:"timestamp"`
}

type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
}
```

### In-Memory Storage

- Use `map[string]*Task` for O(1) lookups by ID
- Implement `sync.RWMutex` for concurrent access safety
- Store tasks as pointers to avoid unnecessary copying

## API Endpoints

| Method | Endpoint    | Description          | Request Body      | Response     |
| ------ | ----------- | -------------------- | ----------------- | ------------ |
| GET    | /health     | Health check         | None              | Status (200) |
| POST   | /tasks      | Create a new task    | CreateTaskRequest | Task (201)   |
| GET    | /tasks      | Get all tasks        | None              | []Task (200) |
| GET    | /tasks/{id} | Get task by ID       | None              | Task (200)   |
| PUT    | /tasks/{id} | Update existing task | UpdateTaskRequest | Task (200)   |
| DELETE | /tasks/{id} | Delete task          | None              | None (204)   |

## Error Handling

### HTTP Status Codes

- **200 OK**: Successful GET/PUT operations
- **201 Created**: Successful POST operations
- **204 No Content**: Successful DELETE operations
- **400 Bad Request**: Invalid JSON or validation errors
- **404 Not Found**: Task not found
- **405 Method Not Allowed**: Invalid HTTP method
- **500 Internal Server Error**: Unexpected server errors

### Error Response Format

All errors return JSON in the format:

```json
{
  "error": "error_type",
  "message": "Human readable error message"
}
```

### Validation Rules

- Title: Required, 1-200 characters, non-empty after trimming
- Description: Optional, max 1000 characters
- ID: Must be valid UUID format for lookups

## Concurrency and Thread Safety

### Repository Level

- Use `sync.RWMutex` for protecting the task map
- Read operations use `RLock()` for concurrent reads
- Write operations use `Lock()` for exclusive access
- Proper lock/unlock patterns with defer statements

### ID Generation

- Use `crypto/rand` with UUID v4 for unique task IDs
- Thread-safe UUID generation without external dependencies

## Testing Strategy

### Unit Testing

- **Repository Tests**: Test CRUD operations, concurrency, edge cases
- **Service Tests**: Test business logic, validation, error handling
- **Handler Tests**: Test HTTP request/response handling, status codes

### Test Structure

```go
func TestTaskRepository_Create(t *testing.T) {
    // Test cases for successful creation
    // Test cases for duplicate IDs
    // Test cases for nil task handling
}

func TestTaskService_CreateTask(t *testing.T) {
    // Test cases for valid input
    // Test cases for validation failures
    // Test cases for repository errors
}

func TestTaskHandler_CreateTask(t *testing.T) {
    // Test cases for valid JSON requests
    // Test cases for invalid JSON
    // Test cases for validation errors
    // Test cases for proper status codes
}
```

### Integration Testing

- Test complete HTTP request/response cycles
- Test concurrent access scenarios
- Test error propagation through all layers

## Implementation Considerations

### Package Structure

```
task-manager-api/
├── main.go
├── models/
│   └── task.go
├── repository/
│   └── task_repository.go
├── service/
│   └── task_service.go
├── handlers/
│   └── task_handler.go
└── utils/
    └── response.go
```

### Standard Library Usage

- `net/http`: HTTP server and routing
- `encoding/json`: JSON marshaling/unmarshaling
- `sync`: Mutex for thread safety
- `time`: Timestamp handling
- `crypto/rand`: UUID generation
- `strings`: String manipulation and validation
- `strconv`: String conversions
- `log`: Logging functionality

### Performance Considerations

- In-memory storage provides O(1) access times
- RWMutex allows concurrent reads
- JSON streaming for large responses
- Proper HTTP connection handling

This design provides a solid foundation for learning Go fundamentals while building a functional REST API with proper error handling, concurrency safety, and clean architecture patterns.
