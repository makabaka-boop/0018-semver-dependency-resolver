package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"semver-resolver/internal/service"
	"semver-resolver/internal/store"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return Router(service.New(s))
}

func doJSON(t *testing.T, h http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestHealthz(t *testing.T) {
	h := newTestRouter(t)
	rr := doJSON(t, h, http.MethodGet, "/healthz", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("healthz status = %d", rr.Code)
	}
	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "ok" {
		t.Errorf("status = %q", resp["status"])
	}
}

func TestPublishEndpoint(t *testing.T) {
	h := newTestRouter(t)

	// success
	rr := doJSON(t, h, http.MethodPost, "/v1/packages/app/versions", map[string]interface{}{
		"version": "1.0.0",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("publish status = %d, body=%s", rr.Code, rr.Body.String())
	}

	// invalid semver -> 400
	rr = doJSON(t, h, http.MethodPost, "/v1/packages/app/versions", map[string]interface{}{"version": "bad"})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("invalid semver status = %d", rr.Code)
	}

	// duplicate -> 409
	rr = doJSON(t, h, http.MethodPost, "/v1/packages/app/versions", map[string]interface{}{"version": "1.0.0"})
	if rr.Code != http.StatusConflict {
		t.Errorf("duplicate status = %d", rr.Code)
	}

	// self dependency -> 422
	rr = doJSON(t, h, http.MethodPost, "/v1/packages/app/versions", map[string]interface{}{
		"version": "2.0.0",
		"dependencies": []map[string]interface{}{
			{"package_name": "app", "constraint": "*"},
		},
	})
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("self dep status = %d", rr.Code)
	}
}

func TestCompareEndpoint(t *testing.T) {
	h := newTestRouter(t)
	rr := doJSON(t, h, http.MethodGet, "/v1/compare?left=1.0.0&right=1.0.1", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("compare status = %d", rr.Code)
	}
	var resp map[string]int
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["result"] != -1 {
		t.Errorf("result = %d, want -1", resp["result"])
	}

	rr = doJSON(t, h, http.MethodGet, "/v1/compare?left=bad&right=1.0.0", nil)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("invalid compare status = %d", rr.Code)
	}
}

func TestResolveCycleEndpoint(t *testing.T) {
	h := newTestRouter(t)
	_ = doJSON(t, h, http.MethodPost, "/v1/packages/a/versions", map[string]interface{}{
		"version":      "1.0.0",
		"dependencies": []map[string]interface{}{{"package_name": "b", "constraint": "*"}},
	})
	_ = doJSON(t, h, http.MethodPost, "/v1/packages/b/versions", map[string]interface{}{
		"version":      "1.0.0",
		"dependencies": []map[string]interface{}{{"package_name": "a", "constraint": "*"}},
	})

	rr := doJSON(t, h, http.MethodPost, "/v1/resolve", map[string]interface{}{"package_name": "a", "constraint": "1.0.0"})
	if rr.Code != http.StatusConflict {
		t.Errorf("cycle status = %d, body=%s", rr.Code, rr.Body.String())
	}
}
