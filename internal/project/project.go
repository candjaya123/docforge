package project

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var idPattern = regexp.MustCompile(`(?m)^  id: "([0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})"$`)

func Init(root, name string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if info, statErr := os.Lstat(root); statErr == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return "", fmt.Errorf("project root must be a real directory")
	} else if statErr != nil && !os.IsNotExist(statErr) {
		return "", statErr
	}
	path := filepath.Join(root, ".docforge", "project.yaml")
	projectDir := filepath.Join(root, ".docforge")
	if info, statErr := os.Lstat(projectDir); statErr == nil && (!info.IsDir() || info.Mode()&os.ModeSymlink != 0) {
		return "", fmt.Errorf(".docforge must be a real directory")
	} else if statErr != nil && !os.IsNotExist(statErr) {
		return "", statErr
	}
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("project.yaml must be a regular file")
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return "", readErr
		}
		match := idPattern.FindSubmatch(data)
		if len(match) != 2 {
			return "", fmt.Errorf("existing project.yaml has no valid UUID v4")
		}
		return string(match[1]), nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("project name is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
	slug := slugify(name)
	if slug == "" {
		return "", fmt.Errorf("project name must contain a letter or number")
	}
	created := time.Now().UTC().Format(time.RFC3339)
	content := fmt.Sprintf("schema_version: 1\nproject:\n  id: \"%s\"\n  name: %q\n  slug: %q\n  language: id\n  created_at: \"%s\"\nsettings:\n  require_material_approval: true\n  allow_external_sources: false\n  qc_target: staging\n  qc_target_build: \"\"\nsources: []\nsecurity:\n  secret_provider: os-keyring\n  production_access: denied\n  allowed_environments: [local, development, staging]\n", id, name, slug, created)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, writeErr := file.WriteString(content)
	closeErr := file.Close()
	if writeErr != nil {
		_ = os.Remove(path)
		return "", writeErr
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return "", closeErr
	}
	return id, nil
}

func slugify(name string) string {
	var slug strings.Builder
	separator := false
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if separator && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			slug.WriteRune(unicode.ToLower(r))
			separator = false
		} else {
			separator = true
		}
	}
	return slug.String()
}

func Resolve(start string) (string, error) {
	current, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		rootInfo, rootErr := os.Lstat(current)
		if rootErr != nil {
			return "", rootErr
		}
		if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("project root path is not a real directory")
		}
		dir := filepath.Join(current, ".docforge")
		dirInfo, dirErr := os.Lstat(dir)
		if dirErr == nil && (!dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0) {
			return "", fmt.Errorf(".docforge is not a real directory")
		}
		path := filepath.Join(dir, "project.yaml")
		info, statErr := os.Lstat(path)
		if statErr == nil && info.Mode().IsRegular() {
			return current, nil
		}
		if statErr != nil && !os.IsNotExist(statErr) {
			return "", statErr
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return "", fmt.Errorf("no registered DocForge project found from %s", start)
}
