# Task Management REST API Documentation

## Overview

A simple Task Management REST API built in Go using the Gin framework that demonstrates RESTful principles, CRUD operations, and in-memory data storage.

## Features

- Create new tasks
- Get all tasks
- Get specific task by ID
- Update existing tasks
- Delete tasks
- Proper error handling and HTTP status codes

## Project Structure

**task_manager**/

- ├── *main.go*
- ├── **controllers**/
- │   └── *task_controller.go*
- ├── **models**/
- │   └── *task.go*
- ├── **data**/
- │   └── *task_service.go*
- ├── **router**/
- │   └── *router.go*
- ├── **docs**/
- │   └── *api_documentation.md*
- └── *go.mod*

## File Descriptions

| File | Purpose |
|------|---------|
| `main.go` | Entry point of the application |
| `controllers/task_controller.go` | Handles HTTP requests and responses |
| `models/task.go` | Defines the Task data structure |
| `data/task_service.go` | Contains business logic and in-memory data storage |
| `router/router.go` | Sets up API routes and Gin router configuration |
| `go.mod` | Module and dependencies definition |

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/tasks` | Get all tasks |
| GET | `/tasks/:id` | Get a specific task by ID |
| POST | `/tasks` | Create a new task |
| PUT | `/tasks/:id` | Update an existing task |
| DELETE | `/tasks/:id` | Delete a task |

## Usage

```bash
go run main.go
```

## API Documentatio

**View Postman collection:** [view](https://khiarinassimanis82-7402193.postman.co/workspace/Khiari-Anis's-Workspace~b76a203e-0942-4372-888a-d13598e4ddfb/collection/49901107-31684c80-f0ba-4a51-b2d0-8072bb6f9ef7?action=share&creator=49901107)
