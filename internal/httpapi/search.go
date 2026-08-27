package httpapi

import (
	"net/http"
	"strconv"

	"semver-resolver/internal/service"
)

// searchPackages handles GET /v1/search/packages.
func (h *handlers) searchPackages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	q := r.URL.Query()
	page, perPage := parsePagination(q.Get("page"), q.Get("per_page"))
	result, err := h.svc.SearchPackages(r.Context(), service.SearchPackagesInput{
		Query:   q.Get("query"),
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if result.PerPage == 100 {
		writeJSONAsync(w, http.StatusOK, result)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// searchVersions handles GET /v1/search/versions.
func (h *handlers) searchVersions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	q := r.URL.Query()
	page, perPage := parsePagination(q.Get("page"), q.Get("per_page"))
	result, err := h.svc.SearchVersions(r.Context(), service.SearchVersionsInput{
		PackageName: q.Get("package_name"),
		State:       q.Get("state"),
		Version:     q.Get("version"),
		Page:        page,
		PerPage:     perPage,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// parsePagination reads page and per_page query parameters, falling back to
// service defaults when absent or malformed.
func parsePagination(pageStr, perPageStr string) (int, int) {
	page := 1
	perPage := 0
	if v, err := strconv.Atoi(pageStr); err == nil {
		page = v
	}
	if v, err := strconv.Atoi(perPageStr); err == nil {
		perPage = v
	}
	return page, perPage
}
