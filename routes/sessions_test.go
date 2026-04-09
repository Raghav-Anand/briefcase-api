package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/raghav-anand/briefcase-internal/models"
)

func TestListSessions(t *testing.T) {
	t.Run("returns paginated sessions", func(t *testing.T) {
		now := time.Now()
		db := &fakeDB{
			listSessions: func(_ context.Context, _, _ string, limit int, _ *time.Time) ([]models.Session, error) {
				sessions := make([]models.Session, limit)
				for i := range sessions {
					sessions[i] = models.Session{ID: "s", Status: "completed", StartedAt: now}
				}
				return sessions, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p1/sessions?limit=3", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		listSessions(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		// limit=3, DB returns 4 (limit+1=4), so has_more=true, 3 items returned
		if body["has_more"] != true {
			t.Error("expected has_more=true")
		}
		sessions := body["sessions"].([]any)
		if len(sessions) != 3 {
			t.Errorf("expected 3 sessions, got %d", len(sessions))
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			listSessions: func(_ context.Context, _, _ string, _ int, _ *time.Time) ([]models.Session, error) {
				return nil, errors.New("db down")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/sessions", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listSessions(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestGetSession(t *testing.T) {
	t.Run("returns session with tool log", func(t *testing.T) {
		db := &fakeDB{
			getSession: func(_ context.Context, _, _, sid string) (*models.Session, error) {
				return &models.Session{ID: sid, Status: "completed"}, nil
			},
			getToolCallLog: func(_ context.Context, _, _, _ string) ([]models.ToolCallEntry, error) {
				return []models.ToolCallEntry{{ToolName: "add_note"}}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p1/sessions/s1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		r.SetPathValue("sid", "s1")
		w := httptest.NewRecorder()

		getSession(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		if body["session"] == nil {
			t.Error("expected session in response")
		}
		log, _ := body["tool_call_log"].([]any)
		if len(log) != 1 {
			t.Errorf("expected 1 tool call log entry, got %d", len(log))
		}
	})

	t.Run("returns 404 for unknown session", func(t *testing.T) {
		db := &fakeDB{
			getSession: func(_ context.Context, _, _, _ string) (*models.Session, error) {
				return nil, errors.New("not found")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/sessions/missing", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("sid", "missing")
		w := httptest.NewRecorder()

		getSession(fakeSvc(db))(w, r)

		if w.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", w.Code)
		}
	})
}
