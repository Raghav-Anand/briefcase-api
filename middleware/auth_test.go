package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// captureHandler records whether the inner handler was called.
type captureHandler struct {
	called bool
}

func (h *captureHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	h.called = true
	w.WriteHeader(http.StatusOK)
}

func nilValidator() *Validator { return &Validator{} }

func TestRequireAuth_MissingHeader(t *testing.T) {
	inner := &captureHandler{}
	handler := RequireAuth(nilValidator(), inner)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/projects", nil)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
	if inner.called {
		t.Error("inner handler should not be called when Authorization header is missing")
	}
}

func TestRequireAuth_WrongScheme(t *testing.T) {
	inner := &captureHandler{}
	handler := RequireAuth(nilValidator(), inner)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/projects", nil)
	r.Header.Set("Authorization", "Basic dXNlcjpwYXNz")

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
	if inner.called {
		t.Error("inner handler should not be called for non-Bearer auth")
	}
}

func TestClaimsFromContext_NilContext(t *testing.T) {
	claims := ClaimsFromContext(nil)
	if claims != nil {
		t.Errorf("expected nil claims from nil context, got %+v", claims)
	}
}

func TestClaimsFromContext_EmptyContext(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	claims := ClaimsFromContext(r.Context())
	if claims != nil {
		t.Errorf("expected nil claims from context without claims, got %+v", claims)
	}
}

func TestCORS_AllowedOrigin(t *testing.T) {
	inner := &captureHandler{}
	handler := CORS(inner)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/projects", nil)
	r.Header.Set("Origin", "http://localhost:5173")

	handler.ServeHTTP(w, r)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("expected CORS header, got %q", got)
	}
}

func TestCORS_UnknownOrigin(t *testing.T) {
	inner := &captureHandler{}
	handler := CORS(inner)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/projects", nil)
	r.Header.Set("Origin", "https://evil.example.com")

	handler.ServeHTTP(w, r)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("should not set CORS header for unknown origin, got %q", got)
	}
}

func TestCORS_Preflight(t *testing.T) {
	inner := &captureHandler{}
	handler := CORS(inner)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("OPTIONS", "/api/projects", nil)
	r.Header.Set("Origin", "https://briefcase.web.app")

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS, got %d", w.Code)
	}
	if inner.called {
		t.Error("inner handler should not be called for OPTIONS preflight")
	}
}
