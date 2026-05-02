package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/raghav-anand/briefcase-internal/models"
	"github.com/raghav-anand/briefcase-internal/storage"
)

func TestListDocs(t *testing.T) {
	t.Run("returns docs", func(t *testing.T) {
		db := &fakeDB{
			listDocs: func(_ context.Context, _, _ string, _ *string) ([]models.RepoDocMeta, error) {
				return []models.RepoDocMeta{
					{ID: "doc-1", Title: "API Reference", DocType: "api_docs", Format: "markdown", Summary: "Overview of the API", Headings: []string{"Introduction", "Endpoints"}},
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/docs", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listDocs(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		docs := body["docs"].([]any)
		if len(docs) != 1 {
			t.Errorf("expected 1 doc, got %d", len(docs))
		}
		doc := docs[0].(map[string]any)
		if doc["summary"] != "Overview of the API" {
			t.Errorf("expected summary, got %v", doc["summary"])
		}
		headings := doc["headings"].([]any)
		if len(headings) != 2 || headings[0] != "Introduction" {
			t.Errorf("unexpected headings: %v", headings)
		}
	})

	t.Run("filters by doc_type", func(t *testing.T) {
		var capturedFilter *string
		db := &fakeDB{
			listDocs: func(_ context.Context, _, _ string, docType *string) ([]models.RepoDocMeta, error) {
				capturedFilter = docType
				return nil, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/docs?doc_type=architecture", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listDocs(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if capturedFilter == nil || *capturedFilter != "architecture" {
			t.Errorf("expected doc_type filter 'architecture', got %v", capturedFilter)
		}
	})

	t.Run("rejects invalid doc_type", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/api/projects/p/docs?doc_type=invalid", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listDocs(fakeSvc(&fakeDB{}))(w, r)

		if w.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", w.Code)
		}
	})
}

func TestGetDoc(t *testing.T) {
	t.Run("returns doc with content", func(t *testing.T) {
		db := &fakeDB{
			getDoc: func(_ context.Context, _, _, did string, _ *storage.GCSClient) (*models.RepoDoc, error) {
				return &models.RepoDoc{
					ID:       did,
					Title:    "Architecture",
					DocType:  "architecture",
					Format:   "markdown",
					Summary:  "System architecture overview",
					Headings: []string{"Overview", "Services"},
					Content:  "graph TD...",
				}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/docs/doc-1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("did", "doc-1")
		w := httptest.NewRecorder()

		getDoc(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		if body["content"] != "graph TD..." {
			t.Errorf("expected content, got %v", body["content"])
		}
		if body["summary"] != "System architecture overview" {
			t.Errorf("expected summary, got %v", body["summary"])
		}
		headings := body["headings"].([]any)
		if len(headings) != 2 || headings[0] != "Overview" {
			t.Errorf("unexpected headings: %v", headings)
		}
	})

	t.Run("returns 404 for unknown doc", func(t *testing.T) {
		db := &fakeDB{
			getDoc: func(_ context.Context, _, _, _ string, _ *storage.GCSClient) (*models.RepoDoc, error) {
				return nil, errors.New("not found")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/docs/missing", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("did", "missing")
		w := httptest.NewRecorder()

		getDoc(fakeSvc(db))(w, r)

		if w.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", w.Code)
		}
	})
}
