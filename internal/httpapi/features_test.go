package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func publishSeed(t *testing.T, h http.Handler) {
	t.Helper()
	_ = doJSON(t, h, http.MethodPost, "/v1/packages/b/versions", map[string]interface{}{"version": "1.2.0"})
	_ = doJSON(t, h, http.MethodPost, "/v1/packages/a/versions", map[string]interface{}{
		"version": "1.0.0",
		"dependencies": []map[string]interface{}{
			{"package_name": "b", "constraint": "^1.0.0"},
		},
	})
}

func TestLockfileEndpoint(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	rr := doJSON(t, h, http.MethodPost, "/v1/lockfile", map[string]interface{}{
		"package_name": "a", "constraint": "^1.0.0",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("lockfile status = %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Entries []struct {
			PackageName string `json:"package_name"`
			Version     string `json:"version"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 2 {
		t.Errorf("entries = %d, want 2", len(resp.Entries))
	}
}

func TestReportEndpoint(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	rr := doJSON(t, h, http.MethodPost, "/v1/report", map[string]interface{}{
		"package_name": "a", "constraint": "^1.0.0",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("report status = %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Entries []struct {
			Chosen string `json:"chosen"`
			Reason string `json:"reason"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 2 || resp.Entries[1].Chosen != "1.2.0" {
		t.Errorf("report entries = %+v", resp.Entries)
	}
}

func TestBatchEndpoint(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	rr := doJSON(t, h, http.MethodPost, "/v1/batch", map[string]interface{}{
		"roots": []map[string]interface{}{
			{"package_name": "a", "constraint": "1.0.0"},
			{"package_name": "nope", "constraint": "*"},
		},
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("batch status = %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Results []struct {
			Tree         interface{} `json:"tree"`
			ErrorMessage string      `json:"error"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("results = %d", len(resp.Results))
	}
	if resp.Results[0].Tree == nil || resp.Results[1].ErrorMessage == "" {
		t.Errorf("results = %+v", resp.Results)
	}
}

func TestSearchPackagesEndpoint(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	rr := doJSON(t, h, http.MethodGet, "/v1/search/packages?query=a&page=1&per_page=10", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("search packages status = %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["total"].(float64) != 1 {
		t.Errorf("total = %v, want 1", resp["total"])
	}
}

func TestSearchVersionsEndpoint(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	rr := doJSON(t, h, http.MethodGet, "/v1/search/versions?state=active", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("search versions status = %d, body=%s", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["total"].(float64) != 2 {
		t.Errorf("total = %v, want 2", resp["total"])
	}
}
