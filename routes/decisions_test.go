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

func TestListDecisions(t *testing.T) {
	t.Run("returns decisions with pagination", func(t *testing.T) {
		now := time.Now()
		db := &fakeDB{
			listDecisions: func(_ context.Context, _, _ string, limit int) ([]models.Decision, error) {
				// Return limit+1 to simulate has_more.
				decisions := make([]models.Decision, limit)
				for i := range decisions {
					decisions[i] = models.Decision{ID: "d", Decision: "Use Firestore", CreatedAt: now}
				}
				return decisions, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/decisions?limit=2", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listDecisions(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		// limit=2, DB receives limit+1=3, returns 3, so has_more=true
		if body["has_more"] != true {
			t.Error("expected has_more=true")
		}
		decisions := body["decisions"].([]any)
		if len(decisions) != 2 {
			t.Errorf("expected 2 decisions in response, got %d", len(decisions))
		}
	})

	t.Run("propagates db error", func(t *testing.T) {
		db := &fakeDB{
			listDecisions: func(_ context.Context, _, _ string, _ int) ([]models.Decision, error) {
				return nil, errors.New("db down")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/decisions", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		w := httptest.NewRecorder()

		listDecisions(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}

func TestGetDecision(t *testing.T) {
	t.Run("returns decision", func(t *testing.T) {
		db := &fakeDB{
			getDecision: func(_ context.Context, _, _, did string) (*models.Decision, error) {
				return &models.Decision{ID: did, Decision: "Use Firestore", Rationale: "Free tier"}, nil
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/decisions/d1", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("did", "d1")
		w := httptest.NewRecorder()

		getDecision(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		if body["id"] != "d1" {
			t.Errorf("expected id 'd1', got %v", body["id"])
		}
	})

	t.Run("returns 404 for unknown decision", func(t *testing.T) {
		db := &fakeDB{
			getDecision: func(_ context.Context, _, _, _ string) (*models.Decision, error) {
				return nil, errors.New("not found")
			},
		}

		r := httptest.NewRequest("GET", "/api/projects/p/decisions/missing", nil)
		r = r.WithContext(authedCtx("u"))
		r.SetPathValue("id", "p")
		r.SetPathValue("did", "missing")
		w := httptest.NewRecorder()

		getDecision(fakeSvc(db))(w, r)

		if w.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", w.Code)
		}
	})
}
