package middleware

import (
	"net/http"
	"slices"
)

var allowedOrigins = []string{
	"https://briefcase-planner.web.app",
	"https://briefcase-planner.firebaseapp.com",
	"https://briefcase-planner.com",
	"http://localhost:5173",
}

// CORS wraps a handler and adds CORS headers for web dashboard origins.
// Reflects the request origin if it is in the allowed list.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if slices.Contains(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		// Handle preflight.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
