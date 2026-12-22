package project

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func TestInitCreatesProjectAndIsIdempotent(t *testing.T) {
	root := t.TempDir()
	id, err := Init(root, "Pantry")
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("expected project UUID")
	}
	path := filepath.Join(root, ".docforge", "project.yaml")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("project file missing: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`created_at: "([^"]+)"`).FindSubmatch(data)
	if len(match) != 2 {
		t.Fatalf("created_at missing: %s", data)
	}
	if _, err := time.Parse(time.RFC3339, string(match[1])); err != nil {
		t.Fatalf("created_at is not RFC3339 UTC: %v", err)
	}
	again, err := Init(root, "Pantry")
	if err != nil || again != id {
		t.Fatalf("repeat init = %q, %v; want same UUID %q", again, err, id)
	}
}

func TestResolveFindsNearestRegisteredAncestor(t *testing.T) {
	root := t.TempDir()
	if _, err := Init(root, "Pantry"); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "src", "api")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(nested)
	if err != nil || got != root {
		t.Fatalf("Resolve() = %q, %v; want %q", got, err, root)
	}
}

func TestResolveDoesNotChooseBetweenSiblingProjects(t *testing.T) {
	parent := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		root := filepath.Join(parent, name)
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := Init(root, name); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := Resolve(parent); err == nil {
		t.Fatalf("Resolve(%q) selected %q despite two sibling projects", parent, got)
	}
}

func TestInitFailurePreservesExistingDocForgeData(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(filepath.Join(dir, "project.yaml"), 0o700); err != nil {
		t.Fatal(err)
	}
	prdPath := filepath.Join(dir, "PRD.md")
	prd := []byte("existing project requirements")
	if err := os.WriteFile(prdPath, prd, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Init(root, "Pantry"); err == nil {
		t.Fatal("expected initialization to reject project.yaml directory")
	}
	got, err := os.ReadFile(prdPath)
	if err != nil || string(got) != string(prd) {
		t.Fatalf("existing PRD changed after failed init: %q, %v", got, err)
	}
}

func TestInitRejectsSymlinkProjectRoot(t *testing.T) {
	actual := t.TempDir()
	link := filepath.Join(t.TempDir(), "project-link")
	if err := os.Symlink(actual, link); err != nil {
		t.Skipf("symlink unavailable on this host: %v", err)
	}
	if _, err := Init(link, "Pantry"); err == nil {
		t.Fatal("Init accepted a symlink root")
	}
	if _, err := os.Stat(filepath.Join(actual, ".docforge")); !os.IsNotExist(err) {
		t.Fatalf("symlink target was modified: %v", err)
	}
}
