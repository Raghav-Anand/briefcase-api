package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/raghav-anand/briefcase-internal/models"
)

func TestListNotes(t *testing.T) {
	t.Run("returns notes", func(t *testing.T) {
		now := time.Now()
		db := &fakeDB{
			listNotes: func(_ context.Context, _, _, _ string, _ int) ([]models.Note, error) {
				return []models.Note{
					{ID: "n1", Content: "Found a bug", NoteType: "bug", CreatedAt: now},
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/notes", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listNotes(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		notes := body["notes"].([]any)
		if len(notes) != 1 {
			t.Errorf("expected 1 note, got %d", len(notes))
		}
	})

	t.Run("rejects invalid note_type filter", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/api/projects/p/notes?note_type=invalid", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listNotes(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestCreateNote(t *testing.T) {
	t.Run("creates note with default type", func(t *testing.T) {
		var captured *models.CreateNoteInput
		db := &fakeDB{
			createNote: func(_ context.Context, _, _ string, n *models.CreateNoteInput) (string, error) {
				captured = n
				return "note-new", nil
			},
		}

		body, _ := json.Marshal(map[string]any{"content": "This is a note"})
		r := httptest.NewRequest("POST", "/api/projects/p/notes", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createNote(fakeSvc(db))(w, r)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		if captured.NoteType != "general" {
			t.Errorf("expected default note_type 'general', got %q", captured.NoteType)
		}
		var resp map[string]any
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["id"] != "note-new" {
			t.Errorf("expected id 'note-new', got %v", resp["id"])
		}
	})

	t.Run("requires content", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"note_type": "bug"})
		r := httptest.NewRequest("POST", "/api/projects/p/notes", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createNote(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("rejects invalid note_type", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"content": "text", "note_type": "invalid"})
		r := httptest.NewRequest("POST", "/api/projects/p/notes", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createNote(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			createNote: func(_ context.Context, _, _ string, _ *models.CreateNoteInput) (string, error) {
				return "", errors.New("db down")
			},
		}

		body, _ := json.Marshal(map[string]any{"content": "note"})
		r := httptest.NewRequest("POST", "/api/projects/p/notes", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createNote(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}
