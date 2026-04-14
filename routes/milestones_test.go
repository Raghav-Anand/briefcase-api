package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raghav-anand/briefcase-internal/models"
)

func TestListMilestones(t *testing.T) {
	t.Run("returns milestones", func(t *testing.T) {
		db := &fakeDB{
			listMilestones: func(_ context.Context, _, _, status string) ([]models.Milestone, error) {
				return []models.Milestone{
					{ID: "m1", Title: "Ship v1", Status: "open"},
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p1/milestones", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		listMilestones(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		ms := body["milestones"].([]any)
		if len(ms) != 1 {
			t.Errorf("expected 1 milestone, got %d", len(ms))
		}
	})
}

func TestCreateMilestone(t *testing.T) {
	t.Run("creates milestone and returns id", func(t *testing.T) {
		var captured *models.CreateMilestoneInput
		db := &fakeDB{
			createMilestone: func(_ context.Context, _, _ string, m *models.CreateMilestoneInput) (string, error) {
				captured = m
				return "ms-new", nil
			},
		}

		body, _ := json.Marshal(map[string]any{
			"title":       "Deploy to prod",
			"description": "Final deployment",
		})
		r := httptest.NewRequest("POST", "/api/projects/p1/milestones", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		createMilestone(fakeSvc(db))(w, r)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["id"] != "ms-new" {
			t.Errorf("expected id 'ms-new', got %v", resp["id"])
		}
		if captured.Title != "Deploy to prod" {
			t.Errorf("expected title 'Deploy to prod', got %q", captured.Title)
		}
	})

	t.Run("requires title", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"description": "desc"})
		r := httptest.NewRequest("POST", "/api/projects/p/milestones", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createMilestone(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("rejects invalid due_date", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"title": "t", "due_date": "not-a-date"})
		r := httptest.NewRequest("POST", "/api/projects/p/milestones", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		createMilestone(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestUpdateMilestone(t *testing.T) {
	t.Run("updates provided fields", func(t *testing.T) {
		var captured map[string]interface{}
		db := &fakeDB{
			updateMilestone: func(_ context.Context, _, _, _ string, updates map[string]interface{}) error {
				captured = updates
				return nil
			},
		}

		body, _ := json.Marshal(map[string]any{"title": "New Title"})
		r := httptest.NewRequest("PATCH", "/api/projects/p/milestones/m1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		w := httptest.NewRecorder()

		updateMilestone(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if captured["title"] != "New Title" {
			t.Errorf("expected title 'New Title' in updates, got %v", captured)
		}
	})

	t.Run("returns 400 with no fields", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{})
		r := httptest.NewRequest("PATCH", "/api/projects/p/milestones/m", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m")
		w := httptest.NewRecorder()

		updateMilestone(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestCompleteMilestone(t *testing.T) {
	t.Run("completes milestone", func(t *testing.T) {
		var completed string
		db := &fakeDB{
			completeMilestone: func(_ context.Context, _, _, mid string) error {
				completed = mid
				return nil
			},
		}

		r := httptest.NewRequest("POST", "/api/projects/p/milestones/m1/complete", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		w := httptest.NewRecorder()

		completeMilestone(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if completed != "m1" {
			t.Errorf("expected to complete 'm1', got %q", completed)
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			completeMilestone: func(_ context.Context, _, _, _ string) error {
				return errors.New("not found")
			},
		}

		r := httptest.NewRequest("POST", "/api/projects/p/milestones/m/complete", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m")
		w := httptest.NewRecorder()

		completeMilestone(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestUncompleteMilestone(t *testing.T) {
	t.Run("reopens milestone", func(t *testing.T) {
		var reopened string
		db := &fakeDB{
			uncompleteMilestone: func(_ context.Context, _, _, mid string) error {
				reopened = mid
				return nil
			},
		}

		r := httptest.NewRequest("POST", "/api/projects/p/milestones/m1/uncomplete", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		w := httptest.NewRecorder()

		uncompleteMilestone(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if reopened != "m1" {
			t.Errorf("expected to reopen 'm1', got %q", reopened)
		}
	})
}

func TestAddMilestoneTask(t *testing.T) {
	t.Run("adds task and returns task_id", func(t *testing.T) {
		db := &fakeDB{
			addMilestoneTask: func(_ context.Context, _, _, _, title, _ string) (string, error) {
				return "task-99", nil
			},
		}

		body, _ := json.Marshal(map[string]any{"title": "Write tests"})
		r := httptest.NewRequest("POST", "/api/projects/p/milestones/m1/tasks", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		w := httptest.NewRecorder()

		addMilestoneTask(fakeSvc(db))(w, r)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["task_id"] != "task-99" {
			t.Errorf("expected task_id 'task-99', got %v", resp["task_id"])
		}
	})

	t.Run("requires title", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{})
		r := httptest.NewRequest("POST", "/api/projects/p/milestones/m/tasks", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m")
		w := httptest.NewRecorder()

		addMilestoneTask(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestCheckMilestoneTask(t *testing.T) {
	t.Run("marks task completed", func(t *testing.T) {
		var gotTaskID string
		var gotCompleted bool
		db := &fakeDB{
			checkMilestoneTask: func(_ context.Context, _, _, _, taskID string, completed bool) error {
				gotTaskID = taskID
				gotCompleted = completed
				return nil
			},
		}

		body, _ := json.Marshal(map[string]any{"completed": true})
		r := httptest.NewRequest("PATCH", "/api/projects/p/milestones/m1/tasks/t1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		r.SetPathValue("tid", "t1")
		w := httptest.NewRecorder()

		checkMilestoneTask(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if gotTaskID != "t1" {
			t.Errorf("expected task 't1', got %q", gotTaskID)
		}
		if !gotCompleted {
			t.Errorf("expected completed=true")
		}
	})

	t.Run("requires completed field", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{})
		r := httptest.NewRequest("PATCH", "/api/projects/p/milestones/m/tasks/t", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m")
		r.SetPathValue("tid", "t")
		w := httptest.NewRecorder()

		checkMilestoneTask(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestRemoveMilestoneTask(t *testing.T) {
	t.Run("removes task", func(t *testing.T) {
		var removedID string
		db := &fakeDB{
			removeMilestoneTask: func(_ context.Context, _, _, _, taskID string) error {
				removedID = taskID
				return nil
			},
		}

		r := httptest.NewRequest("DELETE", "/api/projects/p/milestones/m1/tasks/t1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("mid", "m1")
		r.SetPathValue("tid", "t1")
		w := httptest.NewRecorder()

		removeMilestoneTask(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if removedID != "t1" {
			t.Errorf("expected to remove 't1', got %q", removedID)
		}
	})
}
