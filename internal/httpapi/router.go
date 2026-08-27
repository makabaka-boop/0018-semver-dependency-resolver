package httpapi

import (
	"net/http"

	"semver-resolver/internal/service"
)

// Router builds the HTTP handler with all routes registered.
func Router(svc *service.Service) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		if err := svc.Health(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	h := &handlers{svc: svc}
	mux.HandleFunc("/v1/compare", h.compare)
	mux.HandleFunc("/v1/resolve", h.resolve)
	mux.HandleFunc("/v1/lockfile", h.lockfile)
	mux.HandleFunc("/v1/report", h.report)
	mux.HandleFunc("/v1/batch", h.batch)
	mux.HandleFunc("/v1/search/packages", h.searchPackages)
	mux.HandleFunc("/v1/search/versions", h.searchVersions)
	mux.HandleFunc("/v1/packages/", h.packageRoutes)

	return mux
}

// handlers holds the service dependency for HTTP handlers.
type handlers struct {
	svc *service.Service
}
