package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"claude-visualisator/internal/paths"
)

func TestEndpointsReturnJSONArrays(t *testing.T) {
	srv := &Server{Layout: paths.Layout{
		ClaudeDir:  t.TempDir(), // empty -> every scanner returns no items, no panic
		ProjectDir: t.TempDir(),
	}}
	h := srv.Handler()

	for _, path := range []string{
		"/api/plugins", "/api/marketplaces", "/api/skills", "/api/agents",
		"/api/commands", "/api/hooks", "/api/mcp", "/api/projects",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, rec.Code)
		}
		var body struct {
			Items []json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Errorf("%s: bad json: %v", path, err)
		}
		if body.Items == nil {
			t.Errorf("%s: items is null, want []", path)
		}
	}
}

func TestHealthz(t *testing.T) {
	srv := &Server{Layout: paths.Layout{ClaudeDir: t.TempDir()}}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}
