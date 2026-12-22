package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"docforge/internal/document"
)

func TestWriteRejectsStaleHashAndKeepsCurrentFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".docforge", "PRD.md")
	original := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(root, "PRD", "wrong-hash", original); err == nil {
		t.Fatal("expected stale hash conflict")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(original) {
		t.Fatalf("existing bytes changed: %v", err)
	}
}

func TestWriteAtomicallyReplacesValidDocument(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".docforge", "PRD.md")
	original := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	next := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 2\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nC\n")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(root, "PRD", Hash(original), next); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(next) {
		t.Fatalf("write failed: %v", err)
	}
}

func TestWritePreservesOriginalAndCleansTempWhenReplacementFails(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	original := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nOriginal.\n\n## Scope\nOne action.\n")
	candidate := []byte(strings.Replace(string(original), "Original.", "Replacement.", 1))
	path := filepath.Join(dir, "PRD.md")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "permission failure", err: os.ErrPermission},
		{name: "disk full", err: errors.New("no space left on device")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := writeWithRename(root, "PRD", Hash(original), candidate, false, "", func(string, string) error {
				return tc.err
			})
			if !errors.Is(err, tc.err) {
				t.Fatalf("replacement error=%v; want %v", err, tc.err)
			}
			got, readErr := os.ReadFile(path)
			if readErr != nil || string(got) != string(original) {
				t.Fatalf("original bytes changed after failed replacement: %v", readErr)
			}
			entries, readErr := os.ReadDir(dir)
			if readErr != nil || len(entries) != 1 || entries[0].Name() != "PRD.md" {
				t.Fatalf("temporary or lock files remain after failed replacement: entries=%v err=%v", entries, readErr)
			}
		})
	}
}

func TestConcurrentWritersOnlyOneWinsAndCleansTemporaryFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	original := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nStart.\n\n## Scope\nOne stock update.\n")
	first := []byte(strings.Replace(string(original), "Context\nStart.", "Context\nFirst.", 1))
	second := []byte(strings.Replace(string(original), "Context\nStart.", "Context\nSecond.", 1))
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), original, 0o600); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	var group sync.WaitGroup
	for _, candidate := range [][]byte{first, second} {
		group.Add(1)
		go func(candidate []byte) {
			defer group.Done()
			<-start
			results <- Write(root, "PRD", Hash(original), candidate)
		}(candidate)
	}
	close(start)
	group.Wait()
	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("successful writers=%d; want exactly one", wins)
	}
	final, err := Read(root, "PRD")
	if err != nil || (string(final) != string(first) && string(final) != string(second)) {
		t.Fatalf("final document is not one complete candidate: err=%v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "PRD.md" {
		t.Fatalf("write left temporary or lock files: %v", entries)
	}
}

func TestReadAndWriteRejectDocumentSymlink(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	data := []byte("outside secret content")
	if err := os.WriteFile(outside, data, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "PRD.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable on this host: %v", err)
	}
	if _, err := Read(root, "PRD"); err == nil {
		t.Fatal("Read followed a document symlink")
	}
	valid := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := Write(root, "PRD", Hash(data), valid); err == nil {
		t.Fatal("Write accepted a document symlink")
	}
	got, err := os.ReadFile(outside)
	if err != nil || string(got) != string(data) {
		t.Fatalf("outside target changed: %q, %v", got, err)
	}
}

func TestWriteAddsVersionedPRDFingerprintToDerivedDocument(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	prd := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	tdd := []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\nA\n\n## Design Decisions\nB\n")
	if err := Write(root, "TDD", "", tdd); err != nil {
		t.Fatal(err)
	}
	written, err := Read(root, "TDD")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := document.Parse("TDD", written)
	if err != nil || parsed.DependencyFingerprintVersion != 1 || parsed.DependencyFingerprints["PRD"] != Hash(prd) {
		t.Fatalf("fingerprint document=%#v err=%v", parsed, err)
	}
}

func TestOrdinaryWriteCannotSilentlyRepairMissingFingerprint(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	tdd := []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\nA\n\n## Design Decisions\nB\n")
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), prd, 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "TDD.md")
	if err := os.WriteFile(path, tdd, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(root, "TDD", Hash(tdd), tdd); err == nil {
		t.Fatal("ordinary write silently filled a missing dependency fingerprint")
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(tdd) {
		t.Fatalf("missing-fingerprint document changed: %v", err)
	}
}

func TestRefreshingDerivedDocumentRejectsPRDChangedSinceImpactWasCalculated(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	prdBefore := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := Write(root, "PRD", "", prdBefore); err != nil {
		t.Fatal(err)
	}
	prdAfter := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 2\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nChanged\n")
	if err := Write(root, "PRD", Hash(prdBefore), prdAfter); err != nil {
		t.Fatal(err)
	}
	tdd := []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\nA\n\n## Design Decisions\nB\n")
	err := WriteRefreshingDependenciesForPRD(root, "TDD", "", Hash(prdBefore), tdd)
	if err == nil {
		t.Fatal("sync accepted a PRD different from the one impact was calculated against")
	}
	if _, err := os.Lstat(filepath.Join(root, ".docforge", "TDD.md")); !os.IsNotExist(err) {
		t.Fatalf("stale sync wrote derived document: %v", err)
	}
}
