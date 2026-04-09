package routes

import "net/http"

func listDecisions(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		pg := parsePagination(r)

		decisions, err := svc.DB.ListDecisions(r.Context(), claims.UID, pid, pg.Limit+1)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list decisions.")
			return
		}

		hasMore := len(decisions) > pg.Limit
		if hasMore {
			decisions = decisions[:pg.Limit]
		}

		var nextCursor string
		if hasMore && len(decisions) > 0 {
			nextCursor = decisions[len(decisions)-1].CreatedAt.Format("2006-01-02T15:04:05Z")
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"decisions":   decisions,
			"has_more":    hasMore,
			"next_cursor": nextCursor,
		})
	}
}

func getDecision(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		did := r.PathValue("did")

		decision, err := svc.DB.GetDecision(r.Context(), claims.UID, pid, did)
		if err != nil {
			writeError(w, http.StatusNotFound, "Decision not found.")
			return
		}

		writeJSON(w, http.StatusOK, decision)
	}
}
