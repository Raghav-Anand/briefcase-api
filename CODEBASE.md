# Codebase Guide

A file-by-file walkthrough of briefcase-api. The goal is to help you understand what each piece does, why it exists, and how the pieces connect.

---

## Big picture first

When the web dashboard makes a request, three things happen in sequence:

1. **CORS** — the CORS middleware runs first (wrapping the entire mux) and handles preflight OPTIONS requests or attaches `Access-Control-*` headers.
2. **Auth** — every `/api/*` route is wrapped by `RequireAuth`, which validates the Google ID token from `Authorization: Bearer`.
3. **Handler** — the route handler talks to Firestore (via `briefcase-internal`) and returns a JSON response.

That's the entire hot path. Everything else is startup or error handling.

---

## Root files

### `main.go`

**The entry point.** On startup:
1. Reads environment variables (`GCP_PROJECT_ID`, `PORT`, `OAUTH_CLIENT_ID`, `GCS_BUCKET`)
2. Initialises the Firestore client (for all DB reads/writes)
3. Optionally initialises the Cloud Storage client (for fetching large docs)
4. Builds the route table and starts the HTTP server

The CORS middleware wraps the entire mux so all routes (including `/health`) respond correctly to preflight.

---

## `middleware/` — HTTP middleware

### `middleware/auth.go`

**Validates Google ID tokens on every authenticated request.** Reads the `Authorization: Bearer <token>` header, calls `auth.VerifyToken` from `briefcase-internal`, and injects the user's identity (`UID`, `Email`, `Name`, `Picture`) into the request context.

Returns `401 {"error": "Invalid or expired authentication token."}` if the header is missing or the token is invalid.

Two exported symbols:
- `RequireAuth(validator, next)` — the middleware function, wraps any `http.Handler`
- `ClaimsFromContext(ctx)` — helper that route handlers call to get the current user's identity

### `middleware/cors.go`

**Adds CORS headers for allowed web dashboard origins.** Reflects the `Origin` header if it is in the allowlist; otherwise no CORS headers are set. Handles OPTIONS preflight with `204 No Content`.

Allowed origins: `https://briefcase.web.app`, `https://briefcase.firebaseapp.com`, `http://localhost:5173`.

---

## `routes/` — HTTP route handlers

### `routes/services.go`

**Two things:** the `DBClient` interface and the `Services` struct.

`DBClient` lists every Firestore method that route handlers call. The real `*db.Client` from `briefcase-internal` satisfies this interface automatically. Tests inject a `fakeDB`.

`Services` is passed to every route handler and bundles `DB` and `GCS`.

### `routes/routes.go`

**Declares every API route.** Uses Go 1.22+ `http.ServeMux` with method+path patterns (e.g. `GET /api/projects/{id}`). All routes are wrapped by `RequireAuth`. No route is reachable without a valid Google ID token.

### `routes/helpers.go`

**Shared utilities used by all route handlers:**
- `writeJSON(w, status, v)` — sets `Content-Type: application/json`, writes status, encodes v
- `writeError(w, status, msg)` — shorthand for `{"error": "msg"}`
- `parsePagination(r)` — parses `?limit` (default 20, max 100) and `?before` (RFC3339 timestamp) query params
- `claimsFromRequest(r)` — extracts `*auth.Claims` from request context

### `routes/user.go`

`GET /api/me` — returns the authenticated user's profile (UID, email, display name, photo URL). Also calls `UpsertUser` to create the Firestore user document on first call, or refresh profile fields on subsequent calls.

### `routes/projects.go`

Project CRUD:
- `GET /api/projects` — list projects (excludes archived by default; `?include_archived=true`)
- `POST /api/projects` — create project (requires `name` and `description`)
- `GET /api/projects/{id}` — get project detail
- `PATCH /api/projects/{id}` — partial update (only provided fields); validates `status` via `validation.ValidateProjectStatus`
- `POST /api/projects/{id}/archive` — archive project

### `routes/sessions.go`

Sessions are read-only from the API (only briefcase-mcp creates/closes them):
- `GET /api/projects/{id}/sessions` — cursor-paginated list (request `limit+1` from DB to detect `has_more`)
- `GET /api/projects/{id}/sessions/{sid}` — session detail plus its full tool call log

### `routes/milestones.go`

- `GET /api/projects/{id}/milestones` — list milestones (optional `?status=open|completed`)
- `POST /api/projects/{id}/milestones` — create milestone (requires `title`; optional `description`, `due_date`)
- `PATCH /api/projects/{id}/milestones/{mid}` — update editable fields (`title`, `description`, `due_date`)
- `POST /api/projects/{id}/milestones/{mid}/complete` — mark complete (decrements `open_milestone_count` on project)

### `routes/decisions.go`

Decisions are read-only from the API (only briefcase-mcp creates them via `log_decision`):
- `GET /api/projects/{id}/decisions` — paginated list
- `GET /api/projects/{id}/decisions/{did}` — single decision detail

### `routes/notes.go`

- `GET /api/projects/{id}/notes` — paginated list (optional `?note_type=general|bug|idea|todo`)
- `POST /api/projects/{id}/notes` — create note from web (defaults `note_type` to `"general"`)

### `routes/docs.go`

Docs are uploaded via MCP; the API provides read access:
- `GET /api/projects/{id}/docs` — list doc metadata (no content; optional `?doc_type=...`)
- `GET /api/projects/{id}/docs/{did}` — full doc including content (fetches from GCS if needed)

---

## Test files

All tests are pure unit tests — no Firebase, Firestore, or network calls.

| File | Tests |
|------|-------|
| `routes/testhelpers_test.go` | `fakeDB`, context helpers |
| `routes/projects_test.go` | All five project CRUD handlers |
| `routes/sessions_test.go` | `listSessions`, `getSession` |
| `routes/milestones_test.go` | All four milestone handlers |
| `routes/decisions_test.go` | `listDecisions`, `getDecision` |
| `routes/notes_test.go` | `listNotes`, `createNote` |
| `routes/docs_test.go` | `listDocs`, `getDoc` |
| `routes/user_test.go` | `getMe` |
| `middleware/auth_test.go` | Auth header parsing, CORS origin reflection, preflight |

The `fakeDB` in `testhelpers_test.go` implements `DBClient` with configurable function fields — each test sets only the functions it cares about, and the rest return safe zero values.

---

## Pagination

All list endpoints support cursor-based pagination:
- Request: `?limit=20&before=<RFC3339 timestamp>`
- Response: `{ "items": [...], "has_more": true, "next_cursor": "<timestamp>" }`

Handlers request `limit+1` items from the DB. If `limit+1` items are returned, `has_more=true` and the last item is dropped from the response; `next_cursor` is set to the timestamp of the last returned item.

---

## Error responses

All errors follow `{ "error": "Human-readable message" }`.

| Status | Meaning |
|--------|---------|
| 400 | Bad request (missing/invalid fields) |
| 401 | Missing or invalid Google ID token |
| 404 | Resource not found |
| 500 | Internal server error (Firestore/GCS failure) |

Internal error details (Firestore paths, error messages) are never included in responses.

---

## `go.mod`

Key direct dependency: `github.com/raghav-anand/briefcase-internal` — all Firestore + GCS operations.

A `replace` directive points to `../briefcase-internal` for local development. In CI, the deploy workflow runs `go mod vendor` after checking out briefcase-internal alongside this repo (using `GH_PAT`), so the replace directive has no effect during Docker build.

---

## `Dockerfile`

Two-stage build:
1. **Builder** — compiles the Go binary with CGO disabled
2. **Runtime** — `alpine:3.19` + `ca-certificates` + the binary

Expects `vendor/` to be present in the build context (populated by CI before `docker build`).

---

## `.github/workflows/deploy.yml`

Runs on every push to `main`:
1. Runs all tests
2. Bumps a semver tag using conventional commits (feat → minor, fix/other → patch, BREAKING → major)
3. Runs `go mod vendor` to bundle all dependencies
4. Authenticates to GCP via Workload Identity Federation
5. Builds and pushes the Docker image to Artifact Registry (`briefcase/api-server:<version>`)
6. Deploys a new Cloud Run revision (`api-server`, `us-central1`)

The Cloud Run service definition (scaling, memory, env vars) lives in `briefcase-infra`.

---

## How it all fits together

```
HTTP request arrives at /api/projects/{id}
        │
        ▼
middleware.CORS
  attaches Access-Control-* headers if origin is allowed
  returns 204 for OPTIONS preflight
        │
        ▼
middleware.RequireAuth
  validates Google ID token from Authorization header
  injects *auth.Claims into context
        │
        ▼
route handler (e.g. getProject)
  calls claimsFromRequest(r)            → gets UID
  calls svc.DB.GetProject(ctx, uid, pid) → reads from Firestore
  calls writeJSON(w, 200, project)       → serialises response
        │
        ▼
JSON response back to web dashboard
```
