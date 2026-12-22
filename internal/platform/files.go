package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"docforge/internal/document"
)

func Hash(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func Read(root, kind string) ([]byte, error) {
	if !validKind(kind) {
		return nil, fmt.Errorf("invalid document kind")
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(canonical, ".docforge")
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("project document directory is not a real directory")
	}
	return readRegular(filepath.Join(dir, kind+".md"))
}

func readRegular(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("document path must be a regular file")
	}
	if info.Size() > 8<<20 {
		return nil, fmt.Errorf("document exceeds 8 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("document changed while opening")
	}
	data, err := io.ReadAll(io.LimitReader(file, (8<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 8<<20 {
		return nil, fmt.Errorf("document exceeds 8 MiB")
	}
	return data, nil
}

func Write(root, kind, expectedHash string, candidate []byte) error {
	return write(root, kind, expectedHash, candidate, false, "")
}

func WriteRefreshingDependencies(root, kind, expectedHash string, candidate []byte) error {
	return write(root, kind, expectedHash, candidate, true, "")
}

// WriteRefreshingDependenciesForPRD also rejects a PRD changed since the
// caller calculated entity-level impact, so a sync cannot bless stale work.
func WriteRefreshingDependenciesForPRD(root, kind, expectedHash, expectedPRDHash string, candidate []byte) error {
	if expectedPRDHash == "" {
		return fmt.Errorf("expected PRD hash is required for dependency sync")
	}
	return write(root, kind, expectedHash, candidate, true, expectedPRDHash)
}

func write(root, kind, expectedHash string, candidate []byte, refresh bool, expectedPRDHash string) error {
	return writeWithRename(root, kind, expectedHash, candidate, refresh, expectedPRDHash, os.Rename)
}

func writeWithRename(root, kind, expectedHash string, candidate []byte, refresh bool, expectedPRDHash string, replace func(string, string) error) error {
	if replace == nil {
		return fmt.Errorf("replacement operation is unavailable")
	}
	if kind != "PRD" && kind != "TDD" && kind != "INFRA" && kind != "TASKS" && kind != "QC" {
		return fmt.Errorf("invalid document kind")
	}
	if _, err := document.Parse(kind, candidate); err != nil {
		return fmt.Errorf("candidate invalid: %w", err)
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	root = canonical
	dir := filepath.Join(root, ".docforge")
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("project document directory is not a real directory")
	}
	target := filepath.Join(dir, kind+".md")
	lockPath := filepath.Join(dir, ".docforge-write.lock")
	lock, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("project is locked or lock unavailable: %w", err)
	}
	_, _ = lock.WriteString("docforge\n")
	_ = lock.Close()
	defer os.Remove(lockPath)

	if info, err := os.Lstat(target); err == nil && (!info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0) {
		return fmt.Errorf("target is not a regular file")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	current, readErr := readRegular(target)
	if os.IsNotExist(readErr) {
		if expectedHash != "" {
			return fmt.Errorf("stale hash: document is absent")
		}
	} else if readErr != nil {
		return readErr
	} else if expectedHash == "" || !strings.EqualFold(Hash(current), expectedHash) {
		return fmt.Errorf("stale hash: document changed since it was read")
	}
	if kind != "PRD" {
		prd, err := readRegular(filepath.Join(dir, "PRD.md"))
		if err != nil {
			return fmt.Errorf("derived document requires saved PRD: %w", err)
		}
		if _, err := document.Parse("PRD", prd); err != nil {
			return fmt.Errorf("saved PRD invalid: %w", err)
		}
		dependencyHash := Hash(prd)
		if expectedPRDHash != "" && dependencyHash != expectedPRDHash {
			return fmt.Errorf("stale dependency: PRD changed while syncing %s", kind)
		}
		var fingerprints map[string]string
		if !refresh && readErr == nil {
			old, parseErr := document.Parse(kind, current)
			if parseErr != nil {
				return fmt.Errorf("derived document is invalid; use docs sync after repairing it: %w", parseErr)
			}
			if old.DependencyFingerprints["PRD"] == "" {
				return fmt.Errorf("derived document has no PRD fingerprint; use docs sync")
			}
			dependencyHash = old.DependencyFingerprints["PRD"]
			fingerprints = old.DependencyFingerprints
		} else {
			fingerprints, err = dependencySnapshot(root, kind, candidate, dependencyHash)
			if err != nil {
				return err
			}
		}
		fingerprints["PRD"] = dependencyHash
		candidate = withDependencyFingerprints(candidate, fingerprints)
		if _, err := document.Parse(kind, candidate); err != nil {
			return fmt.Errorf("candidate invalid: %w", err)
		}
	}
	temp, err := os.CreateTemp(dir, ".docforge-write-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(0o600); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(candidate); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return replace(name, target)
}

func validKind(kind string) bool {
	return kind == "PRD" || kind == "TDD" || kind == "INFRA" || kind == "TASKS" || kind == "QC"
}

func dependencySnapshot(root, kind string, candidate []byte, prdHash string) (map[string]string, error) {
	fingerprints := map[string]string{"PRD": prdHash}
	parsedCandidate, err := document.Parse(kind, candidate)
	if err != nil {
		return nil, err
	}
	cache := map[string]document.Document{kind: parsedCandidate}
	for _, refs := range document.EntityReferences(parsedCandidate.Body) {
		for _, ref := range refs {
			sourceKind := document.KindForEntityID(ref)
			if sourceKind == "" {
				continue
			}
			source, ok := cache[sourceKind]
			if !ok {
				data, readErr := Read(root, sourceKind)
				if readErr != nil {
					continue
				}
				source, readErr = document.Parse(sourceKind, data)
				if readErr != nil {
					continue
				}
				cache[sourceKind] = source
			}
			if fingerprint, exists := document.EntityFingerprint(source.Body, ref); exists {
				fingerprints[ref] = fingerprint
			}
		}
	}
	return fingerprints, nil
}

func withDependencyFingerprints(data []byte, fingerprints map[string]string) []byte {
	text := string(data)
	block := regexp.MustCompile(`(?ms)^dependency_fingerprints:\n(?:[ \t]+[^\n]*\n)*`)
	text = block.ReplaceAllString(text, "")
	version := regexp.MustCompile(`(?m)^dependency_fingerprint_version: [0-9]+\n`)
	text = version.ReplaceAllString(text, "")
	end := strings.Index(text, "\n---\n")
	if end < 0 {
		return data
	}
	keys := make([]string, 0, len(fingerprints))
	for key := range fingerprints {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var serialized strings.Builder
	serialized.WriteString("\ndependency_fingerprint_version: 1\ndependency_fingerprints:\n")
	for _, key := range keys {
		serialized.WriteString("  " + key + ": " + fingerprints[key] + "\n")
	}
	return []byte(text[:end] + serialized.String() + text[end:])
}
