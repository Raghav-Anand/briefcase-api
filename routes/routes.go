package routes

import (
	"net/http"

	"github.com/raghav-anand/briefcase-api/middleware"
)

// Register mounts all API routes onto mux.
// All /api/* routes require a valid Google ID token.
func Register(mux *http.ServeMux, v *middleware.Validator, svc *Services) {
	auth := func(h http.HandlerFunc) http.Handler {
		return middleware.RequireAuth(v, h)
	}

	// User
	mux.Handle("GET /api/me", auth(getMe(svc)))

	// Projects
	mux.Handle("GET /api/projects", auth(listProjects(svc)))
	mux.Handle("POST /api/projects", auth(createProject(svc)))
	mux.Handle("GET /api/projects/{id}", auth(getProject(svc)))
	mux.Handle("PATCH /api/projects/{id}", auth(updateProject(svc)))
	mux.Handle("POST /api/projects/{id}/archive", auth(archiveProject(svc)))

	// Sessions (read-only)
	mux.Handle("GET /api/projects/{id}/sessions", auth(listSessions(svc)))
	mux.Handle("GET /api/projects/{id}/sessions/{sid}", auth(getSession(svc)))

	// Milestones
	mux.Handle("GET /api/projects/{id}/milestones", auth(listMilestones(svc)))
	mux.Handle("POST /api/projects/{id}/milestones", auth(createMilestone(svc)))
	mux.Handle("PATCH /api/projects/{id}/milestones/{mid}", auth(updateMilestone(svc)))
	mux.Handle("POST /api/projects/{id}/milestones/{mid}/complete", auth(completeMilestone(svc)))
	mux.Handle("POST /api/projects/{id}/milestones/{mid}/uncomplete", auth(uncompleteMilestone(svc)))

	// Milestone tasks
	mux.Handle("POST /api/projects/{id}/milestones/{mid}/tasks", auth(addMilestoneTask(svc)))
	mux.Handle("PATCH /api/projects/{id}/milestones/{mid}/tasks/{tid}", auth(checkMilestoneTask(svc)))
	mux.Handle("DELETE /api/projects/{id}/milestones/{mid}/tasks/{tid}", auth(removeMilestoneTask(svc)))

	// Decisions (read-only from API)
	mux.Handle("GET /api/projects/{id}/decisions", auth(listDecisions(svc)))
	mux.Handle("GET /api/projects/{id}/decisions/{did}", auth(getDecision(svc)))

	// Notes
	mux.Handle("GET /api/projects/{id}/notes", auth(listNotes(svc)))
	mux.Handle("POST /api/projects/{id}/notes", auth(createNote(svc)))

	// Docs (read-only from API)
	mux.Handle("GET /api/projects/{id}/docs", auth(listDocs(svc)))
	mux.Handle("GET /api/projects/{id}/docs/{did}", auth(getDoc(svc)))

	// Repos
	mux.Handle("GET /api/projects/{id}/repos", auth(listRepos(svc)))
	mux.Handle("POST /api/projects/{id}/repos", auth(addRepo(svc)))
	mux.Handle("PATCH /api/projects/{id}/repos/{rid}", auth(updateRepo(svc)))
	mux.Handle("DELETE /api/projects/{id}/repos/{rid}", auth(removeRepo(svc)))
}
