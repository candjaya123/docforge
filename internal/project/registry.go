package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Entry struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	UpdatedAt string `json:"updated_at"`
}
type registryFile struct {
	SchemaVersion int     `json:"schema_version"`
	Projects      []Entry `json:"projects"`
}
type Registry struct{ Path string }

func (r Registry) List() ([]Entry, error) {
	info, statErr := os.Lstat(r.Path)
	if os.IsNotExist(statErr) {
		return []Entry{}, nil
	}
	if statErr != nil {
		return nil, statErr
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("project registry must be a regular file")
	}
	if info.Size() > 4<<20 {
		return nil, fmt.Errorf("project registry exceeds 4 MiB")
	}
	data, err := os.ReadFile(r.Path)
	if err != nil {
		return nil, err
	}
	var state registryFile
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("invalid project registry: %w", err)
	}
	if state.SchemaVersion != 1 {
		return nil, fmt.Errorf("unsupported registry schema version %d", state.SchemaVersion)
	}
	sort.Slice(state.Projects, func(i, j int) bool { return state.Projects[i].Path < state.Projects[j].Path })
	return state.Projects, nil
}

func (r Registry) Register(root string) error {
	release, err := r.lock()
	if err != nil {
		return err
	}
	defer release()
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	data, err := readProjectConfig(root)
	if err != nil {
		return err
	}
	match := idPattern.FindSubmatch(data)
	if len(match) != 2 {
		return fmt.Errorf("project has no valid UUID v4")
	}
	id := string(match[1])
	entries, err := r.List()
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.ID == id && entry.Path != root {
			return fmt.Errorf("project UUID already registered at %s", entry.Path)
		}
		if entry.Path == root {
			return nil
		}
	}
	entries = append(entries, Entry{ID: id, Path: root, UpdatedAt: time.Now().UTC().Format(time.RFC3339)})
	return r.save(entries)
}

func (r Registry) Relink(id, root string) error {
	release, err := r.lock()
	if err != nil {
		return err
	}
	defer release()
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	data, err := readProjectConfig(root)
	if err != nil {
		return err
	}
	match := idPattern.FindSubmatch(data)
	if len(match) != 2 || string(match[1]) != id {
		return fmt.Errorf("target project UUID does not match %s", id)
	}
	entries, err := r.List()
	if err != nil {
		return err
	}
	for i := range entries {
		if entries[i].ID == id {
			entries[i].Path = root
			entries[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			return r.save(entries)
		}
	}
	return fmt.Errorf("project UUID %s is not registered", id)
}

func readProjectConfig(root string) ([]byte, error) {
	dir := filepath.Join(root, ".docforge")
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf(".docforge must be a real directory")
	}
	path := filepath.Join(dir, "project.yaml")
	info, err = os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("project.yaml must be a regular file")
	}
	return os.ReadFile(path)
}

func (r Registry) save(entries []Entry) error {
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o700); err != nil {
		return err
	}
	if info, err := os.Lstat(r.Path); err == nil && (!info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0) {
		return fmt.Errorf("project registry must be a regular file")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	body, err := json.MarshalIndent(registryFile{SchemaVersion: 1, Projects: entries}, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	temp, err := os.CreateTemp(filepath.Dir(r.Path), ".docforge-registry-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if err := temp.Chmod(0o600); err != nil {
		_ = temp.Close()
		return err
	}
	if _, err := temp.Write(body); err != nil {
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
	return os.Rename(name, r.Path)
}

// lock serializes read-modify-write registry operations across CLI processes.
// A lock left by a hard process termination is not reclaimed automatically;
// doing so without proving the owner is gone could lose another update.
func (r Registry) lock() (func(), error) {
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o700); err != nil {
		return nil, err
	}
	lockPath := r.Path + ".lock"
	deadline := time.Now().Add(5 * time.Second)
	for {
		file, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_ = file.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("project registry is locked; check %s", lockPath)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
