package routes

import (
	"encoding/json"
	"net/http"

	"github.com/raghav-anand/briefcase-internal/models"
	"github.com/raghav-anand/briefcase-internal/validation"
)

func listNotes(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		noteType := r.URL.Query().Get("note_type") // optional filter
		pg := parsePagination(r)

		if noteType != "" {
			if err := validation.ValidateNoteType(noteType); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		}

		notes, err := svc.DB.ListNotes(r.Context(), claims.UID, pid, noteType, pg.Limit+1)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list notes.")
			return
		}

		hasMore := len(notes) > pg.Limit
		if hasMore {
			notes = notes[:pg.Limit]
		}

		var nextCursor string
		if hasMore && len(notes) > 0 {
			nextCursor = notes[len(notes)-1].CreatedAt.Format("2006-01-02T15:04:05Z")
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"notes":       notes,
			"has_more":    hasMore,
			"next_cursor": nextCursor,
		})
	}
}

func createNote(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		var body struct {
			Content  string `json:"content"`
			NoteType string `json:"note_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body.")
			return
		}
		if body.Content == "" {
			writeError(w, http.StatusBadRequest, "content is required.")
			return
		}
		if body.NoteType == "" {
			body.NoteType = "general"
		}
		if err := validation.ValidateNoteType(body.NoteType); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		id, err := svc.DB.CreateNote(r.Context(), claims.UID, pid, &models.CreateNoteInput{
			Content:  body.Content,
			NoteType: body.NoteType,
		})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to create note.")
			return
		}

		writeJSON(w, http.StatusCreated, map[string]string{
			"id":      id,
			"message": "Note created.",
		})
	}
}
