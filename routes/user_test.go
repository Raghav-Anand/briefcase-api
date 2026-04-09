package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	internalauth "github.com/raghav-anand/briefcase-internal/auth"
)

func TestGetMe(t *testing.T) {
	t.Run("returns user profile and upserts", func(t *testing.T) {
		var upserted *internalauth.Claims
		db := &fakeDB{
			upsertUser: func(_ context.Context, c *internalauth.Claims) error {
				upserted = c
				return nil
			},
		}

		r := httptest.NewRequest("GET", "/api/me", nil)
		r = r.WithContext(authedCtx("uid-123"))
		w := httptest.NewRecorder()

		getMe(fakeSvc(db))(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var body map[string]any
		json.NewDecoder(w.Body).Decode(&body)
		if body["uid"] != "uid-123" {
			t.Errorf("expected uid 'uid-123', got %v", body["uid"])
		}
		if upserted == nil || upserted.UID != "uid-123" {
			t.Errorf("expected UpsertUser to be called with uid-123, got %v", upserted)
		}
	})

	t.Run("returns 500 if upsert fails", func(t *testing.T) {
		db := &fakeDB{
			upsertUser: func(_ context.Context, _ *internalauth.Claims) error {
				return errors.New("db down")
			},
		}

		r := httptest.NewRequest("GET", "/api/me", nil)
		r = r.WithContext(authedCtx("u"))
		w := httptest.NewRecorder()

		getMe(fakeSvc(db))(w, r)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", w.Code)
		}
	})
}
