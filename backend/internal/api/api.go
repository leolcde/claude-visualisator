// Package api wires the scanners to HTTP endpoints. Every handler is a
// read-only GET returning JSON.
package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"claude-visualisator/internal/paths"
	"claude-visualisator/internal/scanner"
)

// Server holds the resolved path layout.
type Server struct {
	Layout paths.Layout
}

// Handler returns the root mux with CORS applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/overview", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Overview(s.Layout))
	})
	mux.HandleFunc("GET /api/plugins", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Plugins(s.Layout))
	})
	mux.HandleFunc("GET /api/marketplaces", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Marketplaces(s.Layout))
	})
	mux.HandleFunc("GET /api/skills", func(w http.ResponseWriter, r *http.Request) {
		res := scanner.Skills(s.Layout)
		if scope := r.URL.Query().Get("scope"); scope != "" {
			filtered := res.Items[:0:0]
			for _, sk := range res.Items {
				if matchScope(string(sk.Source), scope) {
					filtered = append(filtered, sk)
				}
			}
			res.Items = filtered
		}
		writeJSON(w, http.StatusOK, res)
	})
	mux.HandleFunc("GET /api/agents", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Agents(s.Layout))
	})
	mux.HandleFunc("GET /api/commands", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Commands(s.Layout))
	})
	mux.HandleFunc("GET /api/hooks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Hooks(s.Layout))
	})
	mux.HandleFunc("GET /api/mcp", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.MCP(s.Layout))
	})
	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Settings(s.Layout))
	})
	mux.HandleFunc("GET /api/projects", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Projects(s.Layout))
	})
	mux.HandleFunc("GET /api/projects/{id}/sessions", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Sessions(s.Layout, r.PathValue("id")))
	})

	return withCORS(mux)
}

func matchScope(source, scope string) bool {
	switch scope {
	case "plugin":
		return strings.HasPrefix(source, "plugin:")
	case "user":
		return source == "user"
	case "project":
		return source == "project"
	default:
		return true
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
