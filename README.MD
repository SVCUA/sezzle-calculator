# Sezzle Calculator Assessment

## Overview

This project is a full-stack calculator application built as part of the Sezzle Software Engineering take-home assignment.

The application consists of:

- **Frontend:** React + TypeScript
- **Backend:** Go + Gin
- **Communication:** REST API using JSON
- **Testing:** Unit tests for frontend and backend
- **Containerization:** Docker and Docker Compose

The calculator supports:

- Addition
- Subtraction
- Multiplication
- Division
- Exponentiation (Power)
- Square Root

---

# Architecture

## Backend

The backend follows a layered architecture:

```text
backend/
├── cmd/server
├── internal/
│   ├── handlers
│   ├── services
│   └── models
```

### Responsibilities

**Handlers**

- Receive HTTP requests
- Validate request format
- Return HTTP responses

**Services**

- Contain business logic
- Perform calculator operations
- Handle calculation-specific validation

**Models**

- Define request and response structures

---

## Frontend

```text
frontend/
├── src/
│   ├── components
│   ├── services
│   └── test
```

### Responsibilities

**Components**

- User interface
- State management
- Frontend validation

**Services**

- API communication
- Request/response handling

---

# Design Decisions

## Why POST Instead of GET?

Although a calculator could technically use GET requests, I chose POST because:

- The request represents an operation rather than retrieval of an existing resource.
- Parameters are sent in a JSON body instead of the URL.
- It is easier to extend in the future with additional operations and parameters.
- It avoids URL length limitations.

---

## Why a Single Endpoint?

The API exposes:

```http
POST /api/v1/calculate
```

instead of multiple endpoints such as:

```http
/add
/subtract
/multiply
/divide
```

I initially considered separate endpoints, but a single endpoint reduces duplication because all operations share:

- The same request structure
- Same or Similar validation
- Common response handling

It also makes future operations easier to add.

---

## Why Validate in Both Frontend and Backend?

### Frontend Validation

- Improves user experience
- Provides immediate feedback
- Prevents unnecessary API calls

### Backend Validation

- Enforces business rules
- Protects against invalid requests
- Ensures API integrity even if the frontend is bypassed

Both layers are intentionally validated.

---

# API Documentation

## Endpoint

```http
POST /api/v1/calculate
```

---

## Request

```json
{
  "operation": "add",
  "a": 10,
  "b": 5
}
```

---

## Supported Operations

| Operation | Description    |
| --------- | -------------- |
| add       | Addition       |
| subtract  | Subtraction    |
| multiply  | Multiplication |
| divide    | Division       |
| power     | Exponentiation |
| sqrt      | Square Root    |

---

## Success Response

```json
{
  "result": 15
}
```

---

## Error Response

```json
{
  "error": "division by zero"
}
```

---

# Running the Application

## Prerequisites

- Go 1.26+
- Node.js 24+
- npm
- Docker Desktop (optional/recommended)

---

# Backend Setup

Navigate to:

```bash
cd backend
```

Install dependencies:

```bash
go mod tidy
```

Run:

```bash
go run ./cmd/server
```

The API will start on:

```text
http://localhost:8080
```

---

# Frontend Setup

Navigate to:

```bash
cd frontend
```

Install dependencies:

```bash
npm install
```

Run:

```bash
npm run dev
```

The application will start on:

```text
http://localhost:5173
```

---

# Running Tests

## Backend

```bash
cd backend

go test ./...
```

Coverage:

```bash
go test -cover ./...
```

---

## Frontend

```bash
cd frontend

npm test
```

Coverage:

```bash
npm run coverage
```

---

# Docker

Build containers:

```bash
docker compose build
```

Start containers:

```bash
docker compose up
```

Frontend:

```text
http://localhost:5173
```

Backend:

```text
http://localhost:8080
```

---

# Future Improvements

If additional time were available, I would focus on:

- Improving UI/UX design
- Increasing frontend test coverage
- Adding integration tests
- Implementing multi-stage Docker builds for smaller images
- Expanding API documentation
- Supporting additional mathematical operations

---

# AI Usage

AI tools were used as productivity and learning aids during development.

All design decisions, implementation details, testing strategy, and architectural choices were reviewed and understood before inclusion in the final solution.
