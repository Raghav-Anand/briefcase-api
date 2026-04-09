package routes

import (
	"net/http"

	"github.com/raghav-anand/briefcase-internal/validation"
)

func listDocs(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")

		var docTypeFilter *string
		if dt := r.URL.Query().Get("doc_type"); dt != "" {
			if err := validation.ValidateDocType(dt); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			docTypeFilter = &dt
		}

		docs, err := svc.DB.ListDocs(r.Context(), claims.UID, pid, docTypeFilter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to list docs.")
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"docs": docs})
	}
}

func getDoc(svc *Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFromRequest(r)
		pid := r.PathValue("id")
		did := r.PathValue("did")

		doc, err := svc.DB.GetDoc(r.Context(), claims.UID, pid, did, svc.GCS)
		if err != nil {
			writeError(w, http.StatusNotFound, "Doc not found.")
			return
		}

		writeJSON(w, http.StatusOK, doc)
	}
}
