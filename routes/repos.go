package routes

import (
	"encoding/json"
	"net/http"

	"github.com/raghav-anand/briefcase-internal/models"
)

func listRepos(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		repos, err := svc.DB.ListRepos(r.Context(), claims.UID, pid)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list repos.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"repos": repos})
	}
}

func addRepo(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		var body models.CreateRepoInput
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Name == "" {
			writeError(w, http.StatusBadRequest, "name is required.")
			return
		}
		if body.URL == "" {
			writeError(w, http.StatusBadRequest, "url is required.")
			return
		}

		id, err := svc.DB.AddRepo(r.Context(), claims.UID, pid, &body)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to add repo.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"id":      id,
			"message": "Repo added.",
		})
	}
}

func updateRepo(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		rid := r.PathValue("rid")

		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}

		updates := make(map[string]interface{})
		for _, field := range []string{"name", "url", "description", "language"} {
			v, ok := body[field]
			if !ok {
				continue
			}
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				writeError(w, http.StatusBadRequest, field+" must be a string.")
				return
			}
			if field == "name" && s == "" {
				writeError(w, http.StatusBadRequest, "name must be a non-empty string.")
				return
			}
			updates[field] = s
		}

		if len(updates) == 0 {
			writeError(w, http.StatusBadRequest, "No updatable fields provided.")
			return
		}

		if err := svc.DB.UpdateRepo(r.Context(), claims.UID, pid, rid, updates); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update repo.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Repo updated."})
	}
}

func removeRepo(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		rid := r.PathValue("rid")

		if err := svc.DB.RemoveRepo(r.Context(), claims.UID, pid, rid); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to remove repo.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "Repo removed."})
	}
}
