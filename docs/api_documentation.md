# Task Management REST API Documentation

## Overview

A Task Management REST API built in Go using the Gin framework with MongoDB for persistent data storage. This API demonstrates RESTful principles, CRUD operations, and database integration using the MongoDB Go Driver.

## Features

- Create new tasks
- Get all tasks
- Get specific task by ID
- Update existing tasks
- Delete tasks
- Persistent data storage with MongoDB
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
| `data/task_service.go` | Contains business logic and MongoDB data operations |
| `router/router.go` | Sets up API routes and Gin router configuration |
| `go.mod` | Module and dependencies definition |

## Prerequisites

- Go 1.16 or higher
- MongoDB instance (local or cloud)
- MongoDB Go Driver (`go.mongodb.org/mongo-driver`)

## MongoDB Configuration

The API connects to MongoDB using the following default configuration:

- **MongoDB URI:** `mongodb://localhost:27017`
- **Database Name:** `TaskManagerMongodb`
- **Collection Name:** `Tasks`

To modify the connection settings, update the connection URI in `data/task_service.go`.

## Installation

1. Clone the repository
2. Install dependencies:

    ```bash
    go mod download
    ```

3. Ensure MongoDB is running on `localhost:27017` (or update the connection string)
4. Run the application:

```bash
   go run main.go
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/tasks` | Get all tasks |
| GET | `/tasks/:id` | Get a specific task by ID |
| POST | `/tasks` | Create a new task |
| PUT | `/tasks/:id` | Update an existing task |
| DELETE | `/tasks/:id` | Delete a task |

## HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 OK | Request successful |
| 201 Created | Task created successfully |
| 400 Bad Request | Invalid request body |
| 404 Not Found | Task not found |
| 500 Internal Server Error | Database or server error |

## API Documentation

**View Postman collection:** [view](https://khiarinassimanis82-7402193.postman.co/workspace/Khiari-Anis's-Workspace~b76a203e-0942-4372-888a-d13598e4ddfb/collection/49901107-31684c80-f0ba-4a51-b2d0-8072bb6f9ef7?action=share&creator=49901107)

## Changes from Previous Version

- Replaced in-memory storage with MongoDB persistent storage
- Added MongoDB Go Driver integration
- Maintained backward compatibility with all existing endpoints
- Enhanced error handling for database operations

## Troubleshooting

- **Connection Error:** Ensure MongoDB is running on `localhost:27017`
- **Database Not Found:** The database and collection are created automatically on first insert
