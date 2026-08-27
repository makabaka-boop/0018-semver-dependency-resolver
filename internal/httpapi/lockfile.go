package httpapi

import (
	"encoding/json"
	"net/http"

	"semver-resolver/internal/service"
)

// lockfile handles POST /v1/lockfile.
func (h *handlers) lockfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var in service.ResolveInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "malformed request body")
		return
	}
	lf, err := h.svc.Lockfile(r.Context(), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lf)
}
