package project

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRegistryAddListAndRejectDuplicateIdentity(t *testing.T) {
	appData := t.TempDir()
	first, second := t.TempDir(), t.TempDir()
	id, err := Init(first, "First")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Init(second, "Second"); err != nil {
		t.Fatal(err)
	}
	r := Registry{Path: filepath.Join(appData, "registry.json")}
	if err := r.Register(first); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(first); err != nil {
		t.Fatal(err)
	}
	projects, err := r.List()
	if err != nil || len(projects) != 1 || projects[0].ID != id {
		t.Fatalf("List() = %#v, %v", projects, err)
	}
	if err := r.Relink(id, second); err == nil {
		t.Fatal("expected relink to reject a copy with a different UUID")
	}
}

func TestRegistryRelinksMovedProjectWithoutChangingIdentity(t *testing.T) {
	parent := t.TempDir()
	oldRoot := filepath.Join(parent, "before-move")
	newRoot := filepath.Join(parent, "after-move")
	if err := os.MkdirAll(oldRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	id, err := Init(oldRoot, "Moved project")
	if err != nil {
		t.Fatal(err)
	}
	registry := Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(oldRoot); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(oldRoot, newRoot); err != nil {
		t.Fatal(err)
	}
	if err := registry.Relink(id, newRoot); err != nil {
		t.Fatal(err)
	}
	entries, err := registry.List()
	if err != nil || len(entries) != 1 || entries[0].ID != id || entries[0].Path != newRoot {
		t.Fatalf("relinked registry = %#v, %v; want id %s at %s", entries, err, id, newRoot)
	}
}

func TestRegistryRejectsDuplicateUUIDCopy(t *testing.T) {
	first := t.TempDir()
	id, err := Init(first, "Original project")
	if err != nil {
		t.Fatal(err)
	}
	registry := Registry{Path: filepath.Join(t.TempDir(), "registry.json")}
	if err := registry.Register(first); err != nil {
		t.Fatal(err)
	}
	second := t.TempDir()
	secondConfigDir := filepath.Join(second, ".docforge")
	if err := os.MkdirAll(secondConfigDir, 0o700); err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile(filepath.Join(first, ".docforge", "project.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secondConfigDir, "project.yaml"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(second); err == nil || !strings.Contains(err.Error(), "UUID already registered") {
		t.Fatalf("register duplicate UUID = %v; want explicit duplicate identity error for %s", err, id)
	}
}

func TestRegistryRecoversAfterRegistryFileIsLost(t *testing.T) {
	root := t.TempDir()
	id, err := Init(root, "Recoverable project")
	if err != nil {
		t.Fatal(err)
	}
	registry := Registry{Path: filepath.Join(t.TempDir(), "missing", "registry.json")}
	if err := registry.Register(root); err != nil {
		t.Fatal(err)
	}
	entries, err := registry.List()
	if err != nil || len(entries) != 1 || entries[0].ID != id {
		t.Fatalf("registry recovery = %#v, %v; want project %s", entries, err, id)
	}
}

func TestConcurrentRegistryAddsDoNotLoseEntries(t *testing.T) {
	const count = 12
	appData := t.TempDir()
	r := Registry{Path: filepath.Join(appData, "registry.json")}
	roots := make([]string, count)
	for i := range roots {
		roots[i] = t.TempDir()
		if _, err := Init(roots[i], "Project"); err != nil {
			t.Fatal(err)
		}
	}
	var group sync.WaitGroup
	errs := make(chan error, count)
	for _, root := range roots {
		group.Add(1)
		go func(path string) {
			defer group.Done()
			errs <- r.Register(path)
		}(root)
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	entries, err := r.List()
	if err != nil || len(entries) != count {
		t.Fatalf("registry entries=%d err=%v, want %d", len(entries), err, count)
	}
}
