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

func TestListProjects(t *testing.T) {
	t.Run("returns projects list", func(t *testing.T) {
		db := &fakeDB{
			listProjects: func(_ context.Context, _ string, _ bool) ([]models.Project, error) {
				return []models.Project{
					{ID: "p1", Name: "App One", Status: "active"},
					{ID: "p2", Name: "App Two", Status: "paused"},
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects", nil)
		r = r.WithContext(authedCtx("user-1"))
		w := httptest.NewRecorder()

		listProjects(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		projects, ok := body["projects"].([]any)
		if !ok || len(projects) != 2 {
			t.Errorf("expected 2 projects, got %v", body["projects"])
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			listProjects: func(_ context.Context, _ string, _ bool) ([]models.Project, error) {
				return nil, errors.New("db down")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects", nil)
		r = r.WithContext(authedCtx("u"))
		w := httptest.NewRecorder()

		listProjects(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestCreateProject(t *testing.T) {
	t.Run("creates project and returns id", func(t *testing.T) {
		var captured *models.CreateProjectInput
		db := &fakeDB{
			createProject: func(_ context.Context, _ string, p *models.CreateProjectInput) (string, error) {
				captured = p
				return "proj-xyz", nil
			},
		}

		body, _ := json.Marshal(map[string]any{
			"name":        "My API",
			"description": "A REST API",
			"tech_stack":  []string{"Go"},
		})
		r := httptest.NewRequest("POST", "/api/projects", bytes.NewReader(body))
		r = r.WithContext(authedCtx("user-1"))
		w := httptest.NewRecorder()

		createProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["id"] != "proj-xyz" {
			t.Errorf("expected id 'proj-xyz', got %v", resp["id"])
		}
		if captured.Name != "My API" {
			t.Errorf("expected name 'My API', got %q", captured.Name)
		}
	})

	t.Run("requires name", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"description": "desc"})
		r := httptest.NewRequest("POST", "/api/projects", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		w := httptest.NewRecorder()

		createProject(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("requires description", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"name": "proj"})
		r := httptest.NewRequest("POST", "/api/projects", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		w := httptest.NewRecorder()

		createProject(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			createProject: func(_ context.Context, _ string, _ *models.CreateProjectInput) (string, error) {
				return "", errors.New("firestore unavailable")
			},
		}
		body, _ := json.Marshal(map[string]any{"name": "x", "description": "y"})
		r := httptest.NewRequest("POST", "/api/projects", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		w := httptest.NewRecorder()

		createProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestGetProject(t *testing.T) {
	t.Run("returns project", func(t *testing.T) {
		db := &fakeDB{
			getProject: func(_ context.Context, _, pid string) (*models.Project, error) {
				return &models.Project{ID: pid, Name: "My Project", Status: "active"}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/proj-1", nil)
		r = r.WithContext(authedCtx("user-1"))
		r.SetPathValue("id", "proj-1")
		w := httptest.NewRecorder()

		getProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		if body["id"] != "proj-1" {
			t.Errorf("expected id 'proj-1', got %v", body["id"])
		}
	})

	t.Run("returns 404 on not found", func(t *testing.T) {
		db := &fakeDB{
			getProject: func(_ context.Context, _, _ string) (*models.Project, error) {
				return nil, errors.New("not found")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/missing", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "missing")
		w := httptest.NewRecorder()

		getProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", w.Code)
		}
	})
}

func TestUpdateProject(t *testing.T) {
	t.Run("updates only provided fields", func(t *testing.T) {
		var captured map[string]interface{}
		db := &fakeDB{
			updateProject: func(_ context.Context, _, _ string, updates map[string]interface{}) error {
				captured = updates
				return nil
			},
		}

		body, _ := json.Marshal(map[string]any{"name": "New Name"})
		r := httptest.NewRequest("PATCH", "/api/projects/proj-1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "proj-1")
		w := httptest.NewRecorder()

		updateProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if captured["name"] != "New Name" {
			t.Errorf("expected name 'New Name' in updates, got %v", captured)
		}
		if _, ok := captured["description"]; ok {
			t.Error("description should not be in updates if not provided")
		}
	})

	t.Run("rejects invalid status", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"status": "invalid"})
		r := httptest.NewRequest("PATCH", "/api/projects/p", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		updateProject(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("returns 400 with no fields", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{})
		r := httptest.NewRequest("PATCH", "/api/projects/p", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		updateProject(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestArchiveProject(t *testing.T) {
	t.Run("archives project", func(t *testing.T) {
		var archivedPID string
		db := &fakeDB{
			archiveProject: func(_ context.Context, _, pid string) error {
				archivedPID = pid
				return nil
			},
		}

		r := httptest.NewRequest("POST", "/api/projects/proj-1/archive", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "proj-1")
		w := httptest.NewRecorder()

		archiveProject(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if archivedPID != "proj-1" {
			t.Errorf("expected to archive 'proj-1', got %q", archivedPID)
		}
	})
}
