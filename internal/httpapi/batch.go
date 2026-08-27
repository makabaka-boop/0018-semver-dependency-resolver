package httpapi

import (
	"encoding/json"
	"net/http"

	"semver-resolver/internal/service"
)

// batch handles POST /v1/batch.
func (h *handlers) batch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var in batchRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "malformed request body")
		return
	}
	result, err := h.svc.ResolveBatch(r.Context(), in.Roots)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type batchRequest struct {
	Roots []service.BatchInput `json:"roots"`
}
