package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docforge/internal/document"
	"docforge/internal/project"
	"docforge/internal/qc"
)

func TestProjectsAPIListsEmptyRegistry(t *testing.T) {
	s := New(project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")})
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
func TestRejectsUntrustedHost(t *testing.T) {
	s := New(project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")})
	req := httptest.NewRequest("GET", "http://evil.example/api/v1/projects", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestProjectsAPIRejectsMutationMethodWithoutRegistryWrite(t *testing.T) {
	registryPath := filepath.Join(t.TempDir(), "registry.json")
	server := New(project.Registry{Path: registryPath}).Handler()
	// The v1 API has no request-body endpoint. Even an oversized write attempt
	// must be rejected at method dispatch without reading or changing the registry.
	req := httptest.NewRequest("POST", "http://127.0.0.1:8765/api/v1/projects", strings.NewReader(strings.Repeat("x", (8<<20)+1)))
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d body=%q; want method denied", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(registryPath); !os.IsNotExist(err) {
		t.Fatalf("POST changed the project registry: %v", err)
	}
}

func TestRejectsOriginThatOnlyContainsAllowedHostText(t *testing.T) {
	s := New(project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")})
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects", nil)
	req.Host = "127.0.0.1:8765"
	req.Header.Set("Origin", "http://127.0.0.1:8765.evil.example")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestProjectAPIDoesNotExposePathsThroughEncodedTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Sample"); err != nil {
		t.Fatal(err)
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/api/v1/projects/%2e%2e%2f..%2fetc%2fpasswd/status",
		"/api/v1/projects/00000000-0000-4000-8000-000000000000%2f..%2f..%2fetc/status",
	} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8765"+path, nil)
		req.Host = "127.0.0.1:8765"
		rec := httptest.NewRecorder()
		New(registry).Handler().ServeHTTP(rec, req)
		if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), root) || strings.Contains(rec.Body.String(), "passwd") {
			t.Fatalf("traversal request exposed data: path=%s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestProjectStatusAPIDoesNotExposeEnvSecret(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Secret fixture"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("API_KEY=api-canary-secret-value"), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	entries, err := registry.List()
	if err != nil || len(entries) != 1 {
		t.Fatalf("registry=%v err=%v", entries, err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects/"+entries[0].ID+"/status", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	New(registry).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "api-canary-secret-value") {
		t.Fatalf("status=%d response exposed source secret: %s", rec.Code, rec.Body.String())
	}
}

func TestEmbeddedDashboardIsServed(t *testing.T) {
	s := New(project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")})
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "DocForge") {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("incomplete security headers: %#v", rec.Header())
	}
}

func TestDoctorAndTraceabilityReadAPIs(t *testing.T) {
	root := t.TempDir()
	id, err := project.Init(root, "Sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, ".docforge")
	prd := "---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\ntest\n## Scope\ntest\n\n## Functional Requirements\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: operator\n\n#### Acceptance Criteria\n- AC-STOCK-001: updates stock\n"
	qc := "---\nschema_version: 1\ndocument: QC\nstatus: DRAFT\nrevision: 1\n---\n# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Stock\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: NOT_TESTED\n"
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), []byte(prd), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "QC.md"), []byte(qc), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	s := New(registry).Handler()
	for path, want := range map[string]string{
		"/api/v1/doctor": `"dashboard_embedded":true`,
		"/api/v1/projects/" + id + "/traceability": `"TC-STOCK-001"`,
	} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8765"+path, nil)
		req.Host = "127.0.0.1:8765"
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("GET %s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestQCAPIReturnsMetricsWithTheSameQCSource(t *testing.T) {
	root := t.TempDir()
	id, err := project.Init(root, "Sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, ".docforge")
	prdBody := "# Product Requirements Document\n\n## Context\ntest\n\n## Scope\ntest\n\n## Functional Requirements\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: operator\n\n#### Acceptance Criteria\n- AC-STOCK-001: updates stock\n"
	prd := fmt.Sprintf("---\nschema_version: 1\ndocument: PRD\nstatus: APPROVED\nrevision: 1\napproval:\n  algorithm: sha256-v1\n  actor: tester\n  approved_at: 2026-12-22T00:00:00Z\n  scope: PROJECT\n  content_hash: %s\n---\n%s", document.ApprovalHash([]byte(prdBody)), prdBody)
	qcDoc := "---\nschema_version: 1\ndocument: QC\nstatus: DRAFT\nrevision: 1\n---\n# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Stock\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: NOT_TESTED\n\n#### Expected Result\nStock is updated.\n"
	for name, data := range map[string]string{"PRD.md": prd, "QC.md": qcDoc} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects/"+id+"/qc", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	New(registry).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var envelope struct {
		Data struct {
			qc.Metrics
			Document string `json:"document"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.CasesTotal != 1 || envelope.Data.Document != qcDoc {
		t.Fatalf("QC response doesn't pair metrics with their source: %#v", envelope.Data)
	}
}

func TestDocumentAPIRejectsSymlinkTarget(t *testing.T) {
	root := t.TempDir()
	id, err := project.Init(root, "Sample")
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".docforge", "PRD.md")); err != nil {
		t.Skipf("symlink unavailable on this host: %v", err)
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects/"+id+"/documents/PRD", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	New(registry).Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "outside secret") {
		t.Fatalf("symlink response status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestProjectAPIReportsMovedRootAsGone(t *testing.T) {
	root := t.TempDir()
	id, err := project.Init(root, "Sample")
	if err != nil {
		t.Fatal(err)
	}
	registry := project.Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/projects/"+id+"/status", nil)
	req.Host = "127.0.0.1:8765"
	rec := httptest.NewRecorder()
	New(registry).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "project moved") {
		t.Fatalf("moved status=%d body=%s", rec.Code, rec.Body.String())
	}
}
