package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"docforge/internal/document"
	"docforge/internal/platform"
	"docforge/internal/project"
	"docforge/internal/qc"
	"docforge/internal/validation"
	"docforge/internal/workflow"
)

type Server struct{ registry project.Registry }

//go:embed webdist
var web embed.FS

func New(registry project.Registry) *Server { return &Server{registry: registry} }
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/doctor", s.doctor)
	mux.HandleFunc("/api/v1/projects", s.projects)
	mux.HandleFunc("/api/v1/projects/", s.projectDetail)
	webroot, _ := fs.Sub(web, "webdist")
	mux.Handle("/", http.FileServer(http.FS(webroot)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if parsed, _, err := net.SplitHostPort(r.Host); err == nil {
			host = parsed
		}
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			http.Error(w, "host denied", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || parsed.Host != r.Host || (parsed.Scheme != "http" && parsed.Scheme != "https") {
				http.Error(w, "origin denied", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; connect-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}
func (s *Server) doctor(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method denied", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"schema_version": 1, "data": map[string]any{"status": "preview", "local_only": true, "dashboard_embedded": true, "network_required": false}, "diagnostics": []any{}})
}
func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method denied", http.StatusMethodNotAllowed)
		return
	}
	entries, err := s.registry.List()
	if err != nil {
		http.Error(w, "registry unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"schema_version": 1, "data": entries, "diagnostics": []any{}})
}
func (s *Server) projectDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "method denied", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/"), "/")
	if len(parts) == 2 {
		entries, err := s.registry.List()
		if err != nil {
			http.Error(w, "registry unavailable", 503)
			return
		}
		var root string
		for _, e := range entries {
			if e.ID == parts[0] {
				root = e.Path
				break
			}
		}
		if root == "" {
			http.NotFound(w, r)
			return
		}
		canonical, err := filepath.EvalSymlinks(root)
		if err != nil {
			http.Error(w, "project moved or unavailable", http.StatusGone)
			return
		}
		var value any
		switch parts[1] {
		case "status":
			value = workflow.Inspect(canonical)
		case "qc":
			prd, e1 := platform.Read(canonical, "PRD")
			doc, e2 := platform.Read(canonical, "QC")
			if e1 != nil || e2 != nil {
				http.NotFound(w, r)
				return
			}
			m, e := qc.Coverage(string(prd), string(doc))
			if e != nil {
				http.Error(w, "QC unavailable", 422)
				return
			}
			value = struct {
				qc.Metrics
				Document string `json:"document"`
			}{Metrics: m, Document: string(doc)}
		case "infra":
			doc, e := platform.Read(canonical, "INFRA")
			if e != nil {
				http.NotFound(w, r)
				return
			}
			value = string(doc)
		case "diagnostics":
			validationDiagnostics, validationErr := validation.Project(canonical)
			if validationErr != nil {
				http.Error(w, "validation unavailable", 422)
				return
			}
			value = map[string]any{"documents": workflow.Inspect(canonical).Documents, "validation": validationDiagnostics}
		case "traceability":
			report, traceErr := validation.Traceability(canonical)
			if traceErr != nil {
				http.Error(w, "traceability unavailable", 422)
				return
			}
			value = report
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"schema_version": 1, "data": value, "diagnostics": []any{}})
		return
	}
	if len(parts) != 3 || parts[1] != "documents" {
		http.NotFound(w, r)
		return
	}
	kind := parts[2]
	if kind != "PRD" && kind != "TDD" && kind != "INFRA" && kind != "TASKS" && kind != "QC" {
		http.NotFound(w, r)
		return
	}
	entries, err := s.registry.List()
	if err != nil {
		http.Error(w, "registry unavailable", 503)
		return
	}
	var root string
	for _, e := range entries {
		if e.ID == parts[0] {
			root = e.Path
			break
		}
	}
	if root == "" {
		http.NotFound(w, r)
		return
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		http.Error(w, "project moved or unavailable", http.StatusGone)
		return
	}
	data, err := platform.Read(canonical, kind)
	if err != nil {
		http.Error(w, "document unavailable", 404)
		return
	}
	if _, err = document.Parse(kind, data); err != nil {
		http.Error(w, "document invalid", 422)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Write(data)
}
