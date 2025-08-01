# Requirements Document

## Introduction

This feature implements a RESTful task manager API built in Go for educational purposes. The API will provide basic CRUD operations for managing tasks using an in-memory data store and JSON for data serialization. The focus is on learning Go fundamentals without external frameworks, emphasizing core language features, HTTP handling, and JSON processing.

## Requirements

### Requirement 1

**User Story:** As a developer learning Go, I want to create tasks through an API endpoint, so that I can understand how to handle HTTP POST requests and JSON parsing in Go.

#### Acceptance Criteria

1. WHEN a POST request is made to /tasks with valid JSON task data THEN the system SHALL create a new task and return HTTP 201 with the created task
2. WHEN a POST request is made to /tasks with invalid JSON THEN the system SHALL return HTTP 400 with an error message
3. WHEN a POST request is made to /tasks with missing required fields THEN the system SHALL return HTTP 400 with validation error details
4. WHEN a task is created THEN the system SHALL assign a unique ID to the task

### Requirement 2

**User Story:** As a developer learning Go, I want to retrieve tasks through API endpoints, so that I can understand how to handle HTTP GET requests and JSON serialization in Go.

#### Acceptance Criteria

1. WHEN a GET request is made to /tasks THEN the system SHALL return HTTP 200 with a JSON array of all tasks
2. WHEN a GET request is made to /tasks/{id} with a valid task ID THEN the system SHALL return HTTP 200 with the specific task in JSON format
3. WHEN a GET request is made to /tasks/{id} with an invalid task ID THEN the system SHALL return HTTP 404 with an error message
4. WHEN no tasks exist and GET /tasks is called THEN the system SHALL return HTTP 200 with an empty JSON array

### Requirement 3

**User Story:** As a developer learning Go, I want to update existing tasks through an API endpoint, so that I can understand how to handle HTTP PUT requests and data modification in Go.

#### Acceptance Criteria

1. WHEN a PUT request is made to /tasks/{id} with valid JSON task data THEN the system SHALL update the existing task and return HTTP 200 with the updated task
2. WHEN a PUT request is made to /tasks/{id} with an invalid task ID THEN the system SHALL return HTTP 404 with an error message
3. WHEN a PUT request is made to /tasks/{id} with invalid JSON THEN the system SHALL return HTTP 400 with an error message
4. WHEN a PUT request is made to /tasks/{id} with missing required fields THEN the system SHALL return HTTP 400 with validation error details

### Requirement 4

**User Story:** As a developer learning Go, I want to delete tasks through an API endpoint, so that I can understand how to handle HTTP DELETE requests and data removal in Go.

#### Acceptance Criteria

1. WHEN a DELETE request is made to /tasks/{id} with a valid task ID THEN the system SHALL remove the task and return HTTP 204
2. WHEN a DELETE request is made to /tasks/{id} with an invalid task ID THEN the system SHALL return HTTP 404 with an error message
3. WHEN a task is deleted THEN the system SHALL permanently remove it from the in-memory store

### Requirement 5

**User Story:** As a developer learning Go, I want the API to use proper HTTP status codes and error handling, so that I can learn Go's error handling patterns and HTTP best practices.

#### Acceptance Criteria

1. WHEN any API endpoint encounters an error THEN the system SHALL return appropriate HTTP status codes (400, 404, 500)
2. WHEN an error occurs THEN the system SHALL return a consistent JSON error response format
3. WHEN the server starts THEN the system SHALL log the listening port and any startup errors
4. WHEN invalid HTTP methods are used on endpoints THEN the system SHALL return HTTP 405 Method Not Allowed

### Requirement 6

**User Story:** As a developer learning Go, I want tasks to have a structured data model, so that I can understand Go structs, JSON tags, and data validation.

#### Acceptance Criteria

1. WHEN a task is created or updated THEN the system SHALL validate that the task has a title (required field)
2. WHEN a task is stored THEN the system SHALL include fields for ID, title, description, completed status, and timestamps
3. WHEN JSON is marshaled or unmarshaled THEN the system SHALL use appropriate JSON tags for field mapping
4. WHEN a task is created THEN the system SHALL automatically set creation and update timestamps
5. WHEN a task is updated THEN the system SHALL automatically update the modification timestamp

### Requirement 7

**User Story:** As a developer learning Go, I want a health check endpoint, so that I can verify the API is running and learn basic HTTP endpoint implementation.

#### Acceptance Criteria

1. WHEN a GET request is made to /health THEN the system SHALL return HTTP 200 with a JSON response containing status and timestamp
2. WHEN the health endpoint is called THEN the system SHALL return a consistent response format with "status": "ok"
3. WHEN the health endpoint is called THEN the system SHALL include the current timestamp in the response
4. WHEN the server is running THEN the health endpoint SHALL always be available regardless of task data state
