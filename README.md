# Tasky API

A simple task management API built with Go, Chi, and MySQL.

## Table of Contents
- [Prerequisites](#prerequisites)
- [Setup](#setup)
  - [With Docker (Recommended)](#with-docker-recommended)
  - [Manual Setup](#manual-setup)
- [API Documentation](#api-documentation)
- [Features](#features)
- [Development](#development)
- [Project Structure](#project-structure)

## Prerequisites

- Go 1.22+
- MySQL 8.0+
- Docker (optional, for containerized setup)
- golang-migrate (for database migrations)

## Setup

### With Docker (Recommended)

1. Copy the environment file:
   ```bash
   cp .env.example .env
   ```

2. Start the application with Docker Compose:
   ```bash
   docker-compose -f docker/development/docker-compose.yml up --build
   ```

3. Apply database migrations:
   ```bash
   make migrate-up
   ```

The API will be available at `http://localhost:8080`

### Manual Setup

1. Copy the environment file:
   ```bash
   cp .env.example .env
   ```

2. Update the `.env` file with your database credentials.

3. Start MySQL (if not using Docker):
   ```bash
   # Example using Homebrew on macOS
   brew install mysql
   brew services start mysql
   
   # Create database
   mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS tasky;"
   ```

4. Apply database migrations:
   ```bash
   # Install golang-migrate if you haven't
   brew install golang-migrate
   
   # Apply migrations
   make migrate-up
   ```

5. Install dependencies:
   ```bash
   go mod download
   ```

6. Run the application:
   ```bash
   go run cmd/api/main.go
   ```

## API Documentation

### Authentication

#### Register User
- **Endpoint**: `POST /api/v1/register`
- **Request**:
  ```json
  {
    "email": "user@example.com",
    "password": "securepassword123"
  }
  ```
- **Response**:
  ```json
  {
    "id": 1,
    "email": "user@example.com",
    "created_at": "2023-01-01T00:00:00Z"
  }
  ```

#### Login
- **Endpoint**: `POST /api/v1/login`
- **Request**:
  ```json
  {
    "email": "user@example.com",
    "password": "securepassword123"
  }
  ```
- **Response**:
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 86400
  }
  ```

### Tasks

All task endpoints require authentication. Include the JWT token in the `Authorization` header:
```
Authorization: Bearer <your-jwt-token>
```

#### List Tasks
- **Endpoint**: `GET /api/v1/tasks`
- **Query Parameters**:
  - `status` (optional): Filter by status (todo, in_progress, done)
  - `page` (optional, default: 1): Page number
  - `limit` (optional, default: 10): Items per page

#### Create Task
- **Endpoint**: `POST /api/v1/tasks`
- **Request**:
  ```json
  {
    "title": "Complete API documentation",
    "description": "Update README and add API documentation",
    "status": "todo"
  }
  ```

## Features

- User authentication with JWT
- Task management (CRUD operations)
- Bulk task status updates
- Request validation
- Structured logging
- Database migrations
- Containerized development environment
- Unit tests

## Development

### Environment Variables

Copy `.env.example` to `.env` and update the values as needed:
```
# Database
DB_DSN=username:password@tcp(localhost:3306)/tasky?parseTime=true

# Server
PORT=8080

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h
```

### Running Tests

```bash
go test -v ./...
```

### Database Migrations

- Apply migrations:
  ```bash
  make migrate-up
  ```

- Rollback last migration:
  ```bash
  make migrate-down
  ```

### Development with Docker

- Start development environment:
  ```bash
  make dev
  ```

- View logs:
  ```bash
  make dev-logs
  ```

- Stop development environment:
  ```bash
  make dev-down
  ```

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go          # Application entry point
├── internal/
│   ├── api/                # HTTP handlers and routing
│   ├── model/              # Domain models and DTOs
│   ├── repository/         # Database operations
│   └── service/            # Business logic
├── migrations/             # Database migrations
├── docker/                 # Docker configuration
└── pkg/                    # Reusable packages
    ├── database/           # Database connection
    └── validator/          # Request validation
```
