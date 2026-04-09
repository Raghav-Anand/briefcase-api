package routes

import "net/http"

func listSessions(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		pg := parsePagination(r)

		sessions, err := svc.DB.ListSessions(r.Context(), claims.UID, pid, pg.Limit+1, pg.Before)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list sessions.")
			return
		}

		hasMore := len(sessions) > pg.Limit
		if hasMore {
			sessions = sessions[:pg.Limit]
		}

		var nextCursor string
		if hasMore && len(sessions) > 0 {
			nextCursor = sessions[len(sessions)-1].StartedAt.Format("2006-01-02T15:04:05Z")
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"sessions":    sessions,
			"has_more":    hasMore,
			"next_cursor": nextCursor,
		})
	}
}

func getSession(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		sid := r.PathValue("sid")

		session, err := svc.DB.GetSession(r.Context(), claims.UID, pid, sid)
		if err != nil {
			writeError(w, http.StatusNotFound, "Session not found.")
			return
		}

		toolLog, err := svc.DB.GetToolCallLog(r.Context(), claims.UID, pid, sid)
		if err != nil {
			// Non-fatal: return session without log.
			toolLog = nil
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"session":       session,
			"tool_call_log": toolLog,
		})
	}
}
