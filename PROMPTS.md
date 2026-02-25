# PROMPTS.md

This document lists the AI prompts used during development of the full-stack calculator project.

The goal of these prompts was to:

- Generate a clean monorepo structure
- Implement a Go backend with proper validation and tests
- Implement a React + TypeScript frontend
- Increase frontend test coverage meaningfully
- Fix build and lint issues cleanly

---

## 1. Monorepo Scaffold Prompt

Create a monorepo scaffold for a full-stack calculator application with:

- Backend in Go
- Frontend in React + TypeScript (Vite preferred)
- Clean architecture
- Unit and integration test structure
- README with setup instructions
- Optional Docker support

Requirements:
- Backend structure with `cmd/server`, `internal/api/http`, `internal/models`, `internal/calc`
- Frontend structure with typed API client and component separation
- Clear folder tree output
- Commands to run backend and frontend
- Test scaffolding included

Do not implement full business logic yet. Focus on structure and plumbing.

---

## 2. Backend Implementation Prompt

Implement the Go backend service with the following requirements:

- Server runs on :8080
- `GET /healthz` returns `{ "status": "ok" }`
- `POST /api/v1/calc`

Request format:
{
  "op": "add|sub|mul|div|pow|sqrt|pct",
  "a": number,
  "b"?: number
}

Success response:
{ "result": number }

Error response:
{
  "error": {
    "code": string,
    "message": string
  }
}

Validation and edge cases:
- Reject unknown JSON fields
- Missing required fields → 400 INVALID_INPUT
- Unsupported op → 400 INVALID_INPUT
- Division by zero → 400 DIV_BY_ZERO
- Negative sqrt → 400 NEGATIVE_SQRT

Architecture:
- Business logic in `internal/calc`
- Handlers thin and only orchestrating
- DTO validation in `internal/models`
- Centralized error encoding
- Integration tests for routing and validation
- Unit tests for calculator domain

Provide:
- File paths
- Full file contents
- Makefile with run/test targets

---

## 3. Frontend Implementation Prompt

Implement the React + TypeScript frontend using Vite.

Requirements:

- Inputs for A and B
- Operation selector
- Calculate button
- Result display
- Error display (code + message)
- `sqrt` should only require A
- Other operations require both A and B
- Validate before sending API request

API:
POST `/api/v1/calc`

Use Vite proxy for development:
- `/api` forwarded to `http://localhost:8080`

Testing:
- Use Vitest + Testing Library
- Test 1: happy path (add 2 + 3 → 5)
- Test 2: error path (divide by zero → show DIV_BY_ZERO)
- Mock `fetch`
- Ensure `npm test` passes

Keep code clean, minimal, and idiomatic.

---

## 4. Coverage Improvement Prompt

Increase frontend test coverage to ~90%+ with meaningful tests.

Add tests for:

- API client:
  - Network failure (fetch rejects)
  - Non-2xx error JSON parsing
  - Malformed JSON fallback

- CalculatorForm:
  - Validation prevents API call
  - sqrt disables/hides B input
  - Missing B shows validation error

- Home:
  - Renders form and result panel correctly

Constraints:
- Do not artificially inflate coverage
- Do not modify production logic unless necessary
- Use `vi.stubGlobal("fetch", ...)`
- Ensure:
  - `npm test`
  - `npm run test:coverage`
  - `npm run build`
all pass successfully

---

## 5. TypeScript Build Fix Prompt

Fix TypeScript errors caused by using `global.fetch` in tests.

Requirements:
- Replace `global` usage with `globalThis` or `vi.stubGlobal`
- Do not use `@ts-ignore`
- Do not disable ESLint rules
- Ensure:
  - `npm run build`
  - `npm run lint`
  - `npm test`
all pass successfully

---

## Summary

These prompts were used iteratively to:

- Design architecture
- Implement backend and frontend
- Add proper validation
- Improve test coverage
- Resolve build and lint issues cleanly
- Ensure production-style quality gates

All final commands pass:

Backend:
- make test
- go test ./... -race

Frontend:
- npm run lint
- npm run build
- npm test
- npm run test:coverage