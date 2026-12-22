package workflow

import (
	"docforge/internal/document"
	"docforge/internal/platform"
	"os"
	"path/filepath"
	"testing"
)

func TestApproveBindsActorAndScopeToContentHash(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n")
	path := filepath.Join(dir, "PRD.md")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Approve(root, "PRD", "PROJECT", "reviewer", platform.Hash(body)); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := document.Parse("PRD", got)
	if err != nil || parsed.Status != "APPROVED" || parsed.Approval.Actor != "reviewer" {
		t.Fatalf("approval invalid: %#v %v", parsed, err)
	}
}
