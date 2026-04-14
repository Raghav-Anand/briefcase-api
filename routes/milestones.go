package routes

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/raghav-anand/briefcase-internal/models"
)

func listMilestones(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		status := r.URL.Query().Get("status") // "", "open", or "completed"

		milestones, err := svc.DB.ListMilestones(r.Context(), claims.UID, pid, status)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list milestones.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"milestones": milestones})
	}
}

func createMilestone(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		var body struct {
			Title       string                      `json:"title"`
			Description string                      `json:"description"`
			DueDate     string                      `json:"due_date"`
			Tasks       []models.MilestoneTaskInput `json:"tasks"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Title == "" {
			writeError(w, http.StatusBadRequest, "title is required.")
			return
		}

		input := &models.CreateMilestoneInput{
			Title:       body.Title,
			Description: body.Description,
			Tasks:       body.Tasks,
		}
		if body.DueDate != "" {
			t, err := time.Parse(time.RFC3339, body.DueDate)
			if err != nil {
				t, err = time.Parse("2006-01-02", body.DueDate)
				if err != nil {
					writeError(w, http.StatusBadRequest, "due_date must be in RFC3339 or YYYY-MM-DD format.")
					return
				}
			}
			input.DueDate = &t
		}

		id, err := svc.DB.CreateMilestone(r.Context(), claims.UID, pid, input)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to create milestone.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"id":      id,
			"message": "Milestone created.",
		})
	}
}

func updateMilestone(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")

		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}

		updates := make(map[string]interface{})
		if v, ok := body["title"]; ok {
			var title string
			if err := json.Unmarshal(v, &title); err != nil || title == "" {
				writeError(w, http.StatusBadRequest, "title must be a non-empty string.")
				return
			}
			updates["title"] = title
		}
		if v, ok := body["description"]; ok {
			var desc string
			if err := json.Unmarshal(v, &desc); err != nil {
				writeError(w, http.StatusBadRequest, "description must be a string.")
				return
			}
			updates["description"] = desc
		}
		if v, ok := body["due_date"]; ok {
			var dateStr string
			if err := json.Unmarshal(v, &dateStr); err != nil {
				writeError(w, http.StatusBadRequest, "due_date must be a string.")
				return
			}
			t, err := time.Parse(time.RFC3339, dateStr)
			if err != nil {
				t, err = time.Parse("2006-01-02", dateStr)
				if err != nil {
					writeError(w, http.StatusBadRequest, "due_date must be in RFC3339 or YYYY-MM-DD format.")
					return
				}
			}
			updates["due_date"] = t
		}

		if len(updates) == 0 {
			writeError(w, http.StatusBadRequest, "No updatable fields provided.")
			return
		}

		if err := svc.DB.UpdateMilestone(r.Context(), claims.UID, pid, mid, updates); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update milestone.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Milestone updated."})
	}
}

func completeMilestone(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")

		if err := svc.DB.CompleteMilestone(r.Context(), claims.UID, pid, mid); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to complete milestone.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Milestone completed."})
	}
}

func uncompleteMilestone(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")

		if err := svc.DB.UncompleteMilestone(r.Context(), claims.UID, pid, mid); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to reopen milestone.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Milestone reopened."})
	}
}

func addMilestoneTask(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")

		var body struct {
			Title    string `json:"title"`
			RepoName string `json:"repo_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Title == "" {
			writeError(w, http.StatusBadRequest, "title is required.")
			return
		}

		taskID, err := svc.DB.AddMilestoneTask(r.Context(), claims.UID, pid, mid, body.Title, body.RepoName)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to add task.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{"task_id": taskID})
	}
}

func checkMilestoneTask(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")
		tid := r.PathValue("tid")

		var body struct {
			Completed *bool `json:"completed"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Completed == nil {
			writeError(w, http.StatusBadRequest, "completed is required.")
			return
		}

		if err := svc.DB.CheckMilestoneTask(r.Context(), claims.UID, pid, mid, tid, *body.Completed); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update task.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Task updated."})
	}
}

func removeMilestoneTask(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		mid := r.PathValue("mid")
		tid := r.PathValue("tid")

		if err := svc.DB.RemoveMilestoneTask(r.Context(), claims.UID, pid, mid, tid); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to remove task.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Task removed."})
	}
}
