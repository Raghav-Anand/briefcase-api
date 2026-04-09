package routes

import (
	"encoding/json"
	"net/http"

	"github.com/raghav-anand/briefcase-internal/models"
	"github.com/raghav-anand/briefcase-internal/validation"
)

func listProjects(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		includeArchived := r.URL.Query().Get("include_archived") == "true"

		projects, err := svc.DB.ListProjects(r.Context(), claims.UID, includeArchived)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list projects.")
			return
		}

		type projectSummary struct {
			ID                 string   `json:"id"`
			Name               string   `json:"name"`
			Description        string   `json:"description"`
			Status             string   `json:"status"`
			RepoURL            string   `json:"repo_url,omitempty"`
			TechStack          []string `json:"tech_stack,omitempty"`
			LastSessionSummary string   `json:"last_session_summary,omitempty"`
			OpenMilestoneCount int      `json:"open_milestone_count"`
			UpdatedAt          string   `json:"updated_at"`
		}

		summaries := make([]projectSummary, 0, len(projects))
		for _, p := range projects {
			summaries = append(summaries, projectSummary{
				ID:                 p.ID,
				Name:               p.Name,
				Description:        p.Description,
				Status:             p.Status,
				RepoURL:            p.RepoURL,
				TechStack:          p.TechStack,
				LastSessionSummary: p.LastSessionSummary,
				OpenMilestoneCount: p.OpenMilestoneCount,
				UpdatedAt:          p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
			})
		}

		writeJSON(w, http.StatusOK, map[string]any{"projects": summaries})
	}
}

func createProject(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)

		var body struct {
			Name        string   `json:"name"`
			Description string   `json:"description"`
			RepoURL     string   `json:"repo_url"`
			TechStack   []string `json:"tech_stack"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required.")
			return
		}
		if body.Description == "" {
			writeError(w, http.StatusBadRequest, "description is required.")
			return
		}

		id, err := svc.DB.CreateProject(r.Context(), claims.UID, &models.CreateProjectInput{
			Name:        body.Name,
			Description: body.Description,
			RepoURL:     body.RepoURL,
			TechStack:   body.TechStack,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to create project.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"id":      id,
			"message": "Project created.",
		})
	}
}

func getProject(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		project, err := svc.DB.GetProject(r.Context(), claims.UID, pid)
		if err != nil {
			writeError(w, http.StatusNotFound, "Project not found.")
			return
		}

		writeJSON(w, http.StatusOK, project)
	}
}

func updateProject(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}

		updates := make(map[string]interface{})
		if v, ok := body["name"]; ok {
			var name string
			if err := json.Unmarshal(v, &name); err != nil || name == "" {
				writeError(w, http.StatusBadRequest, "name must be a non-empty string.")
				return
			}
			updates["name"] = name
		}
		if v, ok := body["description"]; ok {
			var desc string
			if err := json.Unmarshal(v, &desc); err != nil {
				writeError(w, http.StatusBadRequest, "description must be a string.")
				return
			}
			updates["description"] = desc
		}
		if v, ok := body["status"]; ok {
			var status string
			if err := json.Unmarshal(v, &status); err != nil {
				writeError(w, http.StatusBadRequest, "status must be a string.")
				return
			}
			if err := validation.ValidateProjectStatus(status); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			updates["status"] = status
		}
		if v, ok := body["repo_url"]; ok {
			var repoURL string
			if err := json.Unmarshal(v, &repoURL); err != nil {
				writeError(w, http.StatusBadRequest, "repo_url must be a string.")
				return
			}
			updates["repo_url"] = repoURL
		}
		if v, ok := body["tech_stack"]; ok {
			var stack []string
			if err := json.Unmarshal(v, &stack); err != nil {
				writeError(w, http.StatusBadRequest, "tech_stack must be an array of strings.")
				return
			}
			updates["tech_stack"] = stack
		}

		if len(updates) == 0 {
			writeError(w, http.StatusBadRequest, "No updatable fields provided.")
			return
		}

		if err := svc.DB.UpdateProject(r.Context(), claims.UID, pid, updates); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update project.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Project updated."})
	}
}

func archiveProject(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		if err := svc.DB.ArchiveProject(r.Context(), claims.UID, pid); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to archive project.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Project archived."})
	}
}
