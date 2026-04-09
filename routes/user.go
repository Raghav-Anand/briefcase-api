package routes

import "net/http"

// getMe returns the current user's profile and creates the Firestore user doc on first call.
func getMe(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)

		if err := svc.DB.UpsertUser(r.Context(), claims); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve user profile.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"uid":          claims.UID,
			"email":        claims.Email,
			"display_name": claims.Name,
			"photo_url":    claims.Picture,
		})
	}
}
