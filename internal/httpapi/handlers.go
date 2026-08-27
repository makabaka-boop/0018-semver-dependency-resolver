package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"semver-resolver/internal/service"
)

// compare handles GET /v1/compare?left=..&right=..
func (h *handlers) compare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	left := r.URL.Query().Get("left")
	right := r.URL.Query().Get("right")
	if left == "" || right == "" {
		writeError(w, http.StatusBadRequest, "missing_param", "left and right query parameters are required")
		return
	}
	result, err := h.svc.Compare(r.Context(), left, right)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_version", errorText(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"result": result})
}

// resolve handles POST /v1/resolve
func (h *handlers) resolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	var in service.ResolveInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "malformed request body")
		return
	}
	node, err := h.svc.Resolve(r.Context(), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

// packageRoutes dispatches /v1/packages/{name}/versions[...] routes.
func (h *handlers) packageRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/packages/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", "not found")
		return
	}
	name := parts[0]

	// /v1/packages/{name}/versions
	if len(parts) == 2 && parts[1] == "versions" {
		switch r.Method {
		case http.MethodPost:
			h.publish(w, r, name)
		case http.MethodGet:
			h.listVersions(w, r, name)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		}
		return
	}

	// /v1/packages/{name}/versions/{version}/yank
	if len(parts) == 4 && parts[1] == "versions" && parts[3] == "yank" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		h.yank(w, r, name, parts[2])
		return
	}

	writeError(w, http.StatusNotFound, "not_found", "not found")
}

func (h *handlers) publish(w http.ResponseWriter, r *http.Request, name string) {
	var in publishRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "malformed request body")
		return
	}
	v, err := h.svc.Publish(r.Context(), service.PublishInput{
		PackageName:  name,
		Version:      in.Version,
		Dependencies: in.Dependencies,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *handlers) listVersions(w http.ResponseWriter, r *http.Request, name string) {
	versions, err := h.svc.ListVersions(r.Context(), name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, versions)
}

func (h *handlers) yank(w http.ResponseWriter, r *http.Request, name, version string) {
	var in yankRequest
	_ = json.NewDecoder(r.Body).Decode(&in)
	v, err := h.svc.Yank(r.Context(), service.YankInput{
		PackageName: name,
		Version:     version,
		Actor:       in.Actor,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

type publishRequest struct {
	Version      string                    `json:"version"`
	Dependencies []service.DependencyInput `json:"dependencies"`
}

type yankRequest struct {
	Actor string `json:"actor"`
}

// writeServiceError maps service errors to HTTP status codes.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrRequestCanceled):
		writeError(w, statusClientClosedRequest, "request_canceled", errorText(err))
	case errors.Is(err, service.ErrInvalidVersion):
		writeError(w, http.StatusBadRequest, "invalid_version", errorText(err))
	case errors.Is(err, service.ErrInvalidConstraint):
		writeError(w, http.StatusBadRequest, "invalid_constraint", errorText(err))
	case errors.Is(err, service.ErrInvalidPackage):
		writeError(w, http.StatusBadRequest, "invalid_package", errorText(err))
	case errors.Is(err, service.ErrSelfDependency):
		writeError(w, http.StatusUnprocessableEntity, "self_dependency", errorText(err))
	case errors.Is(err, service.ErrDuplicateVersion):
		writeError(w, http.StatusConflict, "duplicate_version", errorText(err))
	case errors.Is(err, service.ErrAlreadyYanked):
		writeError(w, http.StatusConflict, "already_yanked", errorText(err))
	case errors.Is(err, service.ErrCyclicDependency):
		writeError(w, http.StatusConflict, "cyclic_dependency", errorText(err))
	case errors.Is(err, service.ErrConstraintConflict):
		writeError(w, http.StatusConflict, "constraint_conflict", errorText(err))
	case errors.Is(err, service.ErrNoRoots):
		writeError(w, http.StatusBadRequest, "no_roots", errorText(err))
	case errors.Is(err, service.ErrInvalidState):
		writeError(w, http.StatusBadRequest, "invalid_state", errorText(err))
	case errors.Is(err, service.ErrPackageNotFound), errors.Is(err, service.ErrVersionNotFound):
		writeError(w, http.StatusNotFound, "not_found", errorText(err))
	default:
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	return msg
}
