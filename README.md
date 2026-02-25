# Calculator – Full-Stack Monorepo

A production-style full-stack calculator application built with:

- **Backend:** Go (HTTP microservice)
- **Frontend:** React + TypeScript + Vite
- **Testing:** Go test + Vitest + Testing Library
- **Coverage:** Frontend >90% statements and branches

The project emphasizes clean architecture, strict validation, consistent error handling, and meaningful automated test coverage.

---

## Architecture Overview

This repository follows a monorepo structure to keep backend and frontend closely aligned while maintaining clear separation of concerns.

### Backend

- `backend/internal/api/http` – Routing, handlers, middleware, error encoding
- `backend/internal/models` – DTOs and validation logic
- `backend/internal/calc` – Pure calculator domain functions
- `backend/test/integration` – In-memory HTTP integration tests

### Frontend

- `frontend/src/api` – Typed API contract and API client abstraction
- `frontend/src/components` – UI components (form + result)
- `frontend/src/pages` – Page composition
- `frontend/tests` – UI + API client tests

---

## API Contract

### GET `/healthz`

Response `200`:

```json
{ "status": "ok" }
```

---

### POST `/api/v1/calc`

#### Request

```json
{
  "op": "add|sub|mul|div|pow|sqrt|pct",
  "a": 10,
  "b": 20
}
```

#### Success `200`

```json
{ "result": 30 }
```

#### Error `400`

```json
{
  "error": {
    "code": "DIV_BY_ZERO",
    "message": "division by zero"
  }
}
```

---

## Example API Calls

```bash
curl -X POST http://localhost:8080/api/v1/calc \
  -H "Content-Type: application/json" \
  -d '{"op":"add","a":2,"b":3}'
```

```bash
curl -X POST http://localhost:8080/api/v1/calc \
  -H "Content-Type: application/json" \
  -d '{"op":"div","a":10,"b":0}'
```

---

## Prerequisites

- Go 1.22+
- Node 20+ (LTS recommended)
- npm 10+
- (Optional) Docker + Docker Compose

---

## Local Development

### Backend

```bash
cd backend
make run
```

Backend runs at: http://localhost:8080

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at: http://localhost:5173

In development mode, Vite proxies `/api` requests to the backend.

---

## Testing & Coverage

### Backend

```bash
cd backend
make test
go test ./... -race
```

Includes:
- Unit tests for calculator domain
- Integration tests for routing and validation

### Frontend

```bash
cd frontend
npm test
npm run test:coverage
```

Includes:
- API client error handling tests
- Form validation tests
- Full UI flow tests

---

## Linting & Build

### Frontend

```bash
cd frontend
npm run lint
npm run build
```

---

## Optional Docker

Build and run both services:

```bash
docker compose up --build
```

- Backend: http://localhost:8080
- Frontend: http://localhost:5173

---

## Design Decisions

### Router Choice

Go 1.22 `http.ServeMux` supports method-based patterns and is sufficient for this API size.  
It reduces dependencies while remaining easy to replace if scaling requirements grow.

### Error Model

All errors return a consistent envelope:

```json
{
  "error": {
    "code": "...",
    "message": "..."
  }
}
```

This simplifies frontend mapping and keeps API responses predictable.

### Validation Strategy

- Strict JSON decoding (`DisallowUnknownFields`)
- DTO-level validation
- Clear and consistent `400` responses for invalid input

### Monorepo Structure

Chosen to:

- Keep API contract visible to both services
- Simplify development workflow
- Maintain independent language tooling
- Improve clarity for reviewers

---

## Summary

This implementation provides:

- Clean separation of concerns
- Strict validation and consistent error handling
- End-to-end integration
- Strong automated test coverage
- Production-style project organization