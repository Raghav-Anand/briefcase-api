package routes

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	internalauth "github.com/raghav-anand/briefcase-internal/auth"
	"github.com/raghav-anand/briefcase-api/middleware"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type pagination struct {
	Limit  int
	Before *time.Time
}

func parsePagination(r *http.Request) pagination {
	p := pagination{Limit: 20}
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			p.Limit = n
		}
	}
	if b := r.URL.Query().Get("before"); b != "" {
		if t, err := time.Parse(time.RFC3339, b); err == nil {
			p.Before = &t
		}
	}
	return p
}

func claimsFromRequest(r *http.Request) *internalauth.Claims {
	return middleware.ClaimsFromContext(r.Context())
}
