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

func TestListRepos(t *testing.T) {
	t.Run("returns repos", func(t *testing.T) {
		db := &fakeDB{
			listRepos: func(_ context.Context, _, _ string) ([]models.Repo, error) {
				return []models.Repo{
					{ID: "r1", Name: "briefcase-api", URL: "https://github.com/raghav-anand/briefcase-api"},
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p1/repos", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		listRepos(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		repos := body["repos"].([]any)
		if len(repos) != 1 {
			t.Errorf("expected 1 repo, got %d", len(repos))
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			listRepos: func(_ context.Context, _, _ string) ([]models.Repo, error) {
				return nil, errors.New("db error")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p1/repos", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		listRepos(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestAddRepo(t *testing.T) {
	t.Run("creates repo and returns id", func(t *testing.T) {
		var captured *models.CreateRepoInput
		db := &fakeDB{
			addRepo: func(_ context.Context, _, _ string, r *models.CreateRepoInput) (string, error) {
				captured = r
				return "repo-new", nil
			},
		}

		body, _ := json.Marshal(map[string]any{
			"name": "briefcase-api",
			"url":  "https://github.com/raghav-anand/briefcase-api",
		})
		r := httptest.NewRequest("POST", "/api/projects/p1/repos", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p1")
		w := httptest.NewRecorder()

		addRepo(fakeSvc(db))(w, r)

		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
		}
		var resp map[string]any
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["id"] != "repo-new" {
			t.Errorf("expected id 'repo-new', got %v", resp["id"])
		}
		if captured.Name != "briefcase-api" {
			t.Errorf("expected name 'briefcase-api', got %q", captured.Name)
		}
	})

	t.Run("requires name", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"url": "https://github.com/x/y"})
		r := httptest.NewRequest("POST", "/api/projects/p/repos", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		addRepo(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("requires url", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"name": "myrepo"})
		r := httptest.NewRequest("POST", "/api/projects/p/repos", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		addRepo(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestUpdateRepo(t *testing.T) {
	t.Run("updates provided fields", func(t *testing.T) {
		var captured map[string]interface{}
		db := &fakeDB{
			updateRepo: func(_ context.Context, _, _, _ string, updates map[string]interface{}) error {
				captured = updates
				return nil
			},
		}

		body, _ := json.Marshal(map[string]any{"name": "new-name", "language": "Go"})
		r := httptest.NewRequest("PATCH", "/api/projects/p/repos/r1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("rid", "r1")
		w := httptest.NewRecorder()

		updateRepo(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if captured["name"] != "new-name" {
			t.Errorf("expected name 'new-name' in updates, got %v", captured)
		}
		if captured["language"] != "Go" {
			t.Errorf("expected language 'Go' in updates, got %v", captured)
		}
	})

	t.Run("returns 400 with no fields", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{})
		r := httptest.NewRequest("PATCH", "/api/projects/p/repos/r1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("rid", "r1")
		w := httptest.NewRecorder()

		updateRepo(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})

	t.Run("returns 400 for empty name", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"name": ""})
		r := httptest.NewRequest("PATCH", "/api/projects/p/repos/r1", bytes.NewReader(body))
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("rid", "r1")
		w := httptest.NewRecorder()

		updateRepo(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestRemoveRepo(t *testing.T) {
	t.Run("removes repo", func(t *testing.T) {
		var removed string
		db := &fakeDB{
			removeRepo: func(_ context.Context, _, _, rid string) error {
				removed = rid
				return nil
			},
		}

		r := httptest.NewRequest("DELETE", "/api/projects/p/repos/r1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("rid", "r1")
		w := httptest.NewRecorder()

		removeRepo(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if removed != "r1" {
			t.Errorf("expected to remove 'r1', got %q", removed)
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			removeRepo: func(_ context.Context, _, _, _ string) error {
				return errors.New("not found")
			},
		}

		r := httptest.NewRequest("DELETE", "/api/projects/p/repos/r1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("rid", "r1")
		w := httptest.NewRecorder()

		removeRepo(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}
