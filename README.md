# briefcase-api

REST API for [Briefcase](https://github.com/Raghav-Anand/briefcase-api) — a project progress tracker for agentic coding sessions. Powers the web dashboard with read/write access to all project data. Deployed to Cloud Run via GitHub Actions on every push to `main`.

## Architecture

```
Web Dashboard (React SPA, Firebase Hosting)
        │  REST over HTTPS
        ▼
briefcase-api  (this repo, Cloud Run)
        │  Google ID token validation (JWKS)
        │  Firestore (projects, sessions, milestones, decisions, notes)
        │  Cloud Storage (large docs > 500 KB, read-only from API)
        ▼
briefcase-internal  (shared Go library)
```

All Firestore and Cloud Storage operations go through `briefcase-internal`. Sessions and decisions are created by `briefcase-mcp` (MCP server) only — the API provides read access to those.

---

## Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.22+ | `brew install go` |
| Firebase CLI | latest | `npm install -g firebase-tools` |
| gcloud CLI | latest | [cloud.google.com/sdk](https://cloud.google.com/sdk/docs/install) |

---

## Running Locally

### 1. Start the Firestore emulator

```bash
cd /path/to/briefcase-api
firebase emulators:start --only firestore
```

Firestore emulator runs on `localhost:8080` by default. If that clashes with the API server port, configure a different port and set `FIRESTORE_EMULATOR_HOST` accordingly.

### 2. Set environment variables

```bash
export PORT=8080
export GCP_PROJECT_ID=briefcase-dev
export OAUTH_CLIENT_ID=your-google-oauth-client-id
export GCS_BUCKET=                       # leave empty to skip GCS (large doc downloads will fail)
export FIRESTORE_EMULATOR_HOST=localhost:8081  # adjust to your emulator port
```

### 3. Run the server

```bash
go run .
# → briefcase-api listening on :8080
```

### 4. Smoke test

```bash
# Health check
curl http://localhost:8080/health

# Authenticated endpoint (requires a real Google ID token)
curl -H "Authorization: Bearer <google_id_token>" http://localhost:8080/api/me
```

---

## Running Tests

All tests use in-memory fakes. No Firebase, Firestore, or GCS required.

```bash
go test ./...
```

Expected output:

```
ok  github.com/raghav-anand/briefcase-api/middleware
ok  github.com/raghav-anand/briefcase-api/routes
```

### Run a specific package

```bash
go test ./routes/...      # route handler tests
go test ./middleware/...  # auth + CORS middleware tests
```

### With verbose output

```bash
go test -v ./...
```

### With race detector

```bash
go test -race ./...
```

---

## Test Structure

```
briefcase-api/
├── routes/
│   ├── testhelpers_test.go    ← fakeDB, context helpers
│   ├── projects_test.go       ← list/create/get/update/archive project
│   ├── sessions_test.go       ← list sessions, get session + tool log
│   ├── milestones_test.go     ← list/create/update/complete milestone
│   ├── decisions_test.go      ← list/get decision
│   ├── notes_test.go          ← list/create note
│   ├── docs_test.go           ← list/get doc
│   └── user_test.go           ← GET /api/me
└── middleware/
    └── auth_test.go           ← RequireAuth, CORS, ClaimsFromContext
```

### What is and isn't tested

| Covered by unit tests | Requires integration |
|-----------------------|---------------------|
| All 20 route handlers (happy path + errors) | Google ID token verification (real token) |
| Input validation and error responses | Firestore emulator queries |
| Auth middleware (missing/wrong header) | Cloud Storage doc fetches |
| CORS origin reflection and preflight | End-to-end web dashboard flow |
| Pagination (has_more, next_cursor) | |

---

## API Reference

All endpoints require `Authorization: Bearer <google_id_token>`.  
All responses are JSON. Errors: `{ "error": "message" }`.

### User
```
GET  /api/me
```

### Projects
```
GET    /api/projects
GET    /api/projects?include_archived=true
POST   /api/projects
GET    /api/projects/{id}
PATCH  /api/projects/{id}
POST   /api/projects/{id}/archive
```

### Sessions (read-only)
```
GET    /api/projects/{id}/sessions
GET    /api/projects/{id}/sessions/{sid}
```

### Milestones
```
GET    /api/projects/{id}/milestones
POST   /api/projects/{id}/milestones
PATCH  /api/projects/{id}/milestones/{mid}
POST   /api/projects/{id}/milestones/{mid}/complete
```

### Decisions (read-only)
```
GET    /api/projects/{id}/decisions
GET    /api/projects/{id}/decisions/{did}
```

### Notes
```
GET    /api/projects/{id}/notes
POST   /api/projects/{id}/notes
```

### Docs (read-only)
```
GET    /api/projects/{id}/docs
GET    /api/projects/{id}/docs/{did}
```

### Pagination

All list endpoints support cursor-based pagination:

```
?limit=20&before=<RFC3339 timestamp>
```

Response includes `has_more` and `next_cursor`.

---

## Deployment

Push to `main` — GitHub Actions handles the rest:

1. Runs all tests
2. Bumps a semver tag (conventional commits: `feat` → minor, `fix`/other → patch, `BREAKING` → major)
3. Runs `go mod vendor` (bundles dependencies for Docker)
4. Builds and pushes Docker image to Artifact Registry
5. Deploys new Cloud Run revision

### Required GitHub Secrets

| Secret | Description |
|--------|-------------|
| `GH_PAT` | Personal access token for pulling private `briefcase-internal` module |
| `WIF_PROVIDER` | Workload Identity Federation provider resource name |
| `GCP_SA_EMAIL` | Service account email for deployment |
| `GCP_PROJECT_ID` | GCP project ID |

### Required Cloud Run Environment Variables

Set in `briefcase-infra` (Terraform) or manually in the Cloud Run console:

```
GCP_PROJECT_ID
OAUTH_CLIENT_ID
GCS_BUCKET
```

---

## Environment Variables Reference

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PORT` | No | `8080` | HTTP listen port |
| `GCP_PROJECT_ID` | **Yes** | — | GCP project for Firestore |
| `OAUTH_CLIENT_ID` | **Yes** | — | Google OAuth client ID (validates token `aud` claim) |
| `GCS_BUCKET` | No | — | Cloud Storage bucket for large docs |
| `FIRESTORE_EMULATOR_HOST` | No | — | Set to `localhost:8081` for local dev |
