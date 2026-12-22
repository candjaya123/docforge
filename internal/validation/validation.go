package validation

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"docforge/internal/document"
	"gopkg.in/yaml.v3"
)

type projectFile struct {
	SchemaVersion int `yaml:"schema_version"`
	Project       struct {
		ID        string `yaml:"id"`
		Name      string `yaml:"name"`
		Slug      string `yaml:"slug"`
		Language  string `yaml:"language"`
		CreatedAt string `yaml:"created_at"`
	} `yaml:"project"`
	Settings struct {
		RequireMaterialApproval bool   `yaml:"require_material_approval"`
		AllowExternalSources    bool   `yaml:"allow_external_sources"`
		QCTarget                string `yaml:"qc_target"`
		QCTargetBuild           string `yaml:"qc_target_build"`
	} `yaml:"settings"`
	Sources []struct {
		ID             string `yaml:"id"`
		Path           string `yaml:"path"`
		Kind           string `yaml:"kind"`
		Classification string `yaml:"classification"`
	} `yaml:"sources"`
	Security struct {
		SecretProvider      string   `yaml:"secret_provider"`
		ProductionAccess    string   `yaml:"production_access"`
		AllowedEnvironments []string `yaml:"allowed_environments"`
	} `yaml:"security"`
}

var entityID = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — `)
var acID = regexp.MustCompile(`(?m)^- (AC-[A-Z][A-Z0-9]*-[0-9]{3}):`)
var acLine = regexp.MustCompile(`(?m)^- (AC-[A-Z][A-Z0-9]*-[0-9]{3}):\s*(.*)$`)
var refLine = regexp.MustCompile(`(?m)^- (Requirements|Acceptance Criteria|Design|Environment|Depends On|Cases|Source): (.+)$`)
var tokenID = regexp.MustCompile(`[A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}|SRC-[0-9]{3}`)
var sourceID = regexp.MustCompile(`^SRC-[0-9]{3}$`)
var acceptanceRequirementID = regexp.MustCompile(`^(FR|NFR|BR)-`)
var projectUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var projectSlug = regexp.MustCompile(`^[\p{L}\p{N}]+(?:-[\p{L}\p{N}]+)*$`)

func Project(root string) ([]string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	docDir := filepath.Join(root, ".docforge")
	if info, err := os.Lstat(docDir); err != nil {
		return nil, err
	} else if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe .docforge directory")
	}
	configPath := filepath.Join(docDir, "project.yaml")
	if info, err := os.Lstat(configPath); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("project.yaml must be a regular file")
	}
	config, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	var pf projectFile
	dec := yaml.NewDecoder(strings.NewReader(string(config)))
	dec.KnownFields(true)
	if err := dec.Decode(&pf); err != nil {
		return nil, fmt.Errorf("project.yaml malformed: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("project.yaml must contain one YAML document")
		}
		return nil, fmt.Errorf("project.yaml malformed: %w", err)
	}
	if pf.SchemaVersion != 1 {
		return []string{"SCHEMA_UNSUPPORTED: project.yaml"}, nil
	}
	if !projectUUID.MatchString(pf.Project.ID) || strings.TrimSpace(pf.Project.Name) == "" || !projectSlug.MatchString(pf.Project.Slug) {
		return nil, fmt.Errorf("project.yaml identity requires a UUID v4, name, and slug")
	}
	if pf.Project.Language == "" || pf.Settings.QCTarget == "" || pf.Security.SecretProvider == "" || len(pf.Security.AllowedEnvironments) == 0 {
		return nil, fmt.Errorf("project.yaml is missing required settings or security fields")
	}
	createdAt, err := time.Parse(time.RFC3339, pf.Project.CreatedAt)
	_, createdOffset := createdAt.Zone()
	if err != nil || createdOffset != 0 {
		return nil, fmt.Errorf("project.yaml created_at must be RFC3339")
	}
	if len(pf.Settings.QCTargetBuild) > 256 || strings.ContainsAny(pf.Settings.QCTargetBuild, "\r\n\x00") {
		return nil, fmt.Errorf("project.yaml qc_target_build must be a bounded single-line value")
	}
	if pf.Security.ProductionAccess != "denied" {
		return nil, fmt.Errorf("production access is disabled by DocForge v1")
	}
	for _, environment := range pf.Security.AllowedEnvironments {
		if !hasValue([]string{"local", "development", "staging"}, environment) {
			return nil, fmt.Errorf("unsupported allowed environment %q", environment)
		}
	}
	if !hasValue(pf.Security.AllowedEnvironments, pf.Settings.QCTarget) {
		return nil, fmt.Errorf("project.yaml qc_target must be an allowed environment")
	}
	if pf.Settings.QCTarget == "production" && pf.Security.ProductionAccess == "denied" {
		return nil, fmt.Errorf("project.yaml denies production access")
	}

	diagnostics := []string{}
	declared := map[string]string{}
	sourcePaths := map[string]bool{}
	for _, src := range pf.Sources {
		if !sourceID.MatchString(src.ID) || src.Path == "" || strings.ContainsRune(src.Path, '\x00') || src.Kind == "" || !hasValue([]string{"public", "internal", "confidential", "restricted"}, src.Classification) {
			return nil, fmt.Errorf("project.yaml source requires SRC-NNN id, path, kind, and classification")
		}
		if _, exists := declared[src.ID]; exists {
			return nil, fmt.Errorf("ID_DUPLICATE: %s", src.ID)
		}
		declared[src.ID] = "project.yaml"
		if sourcePaths[src.Path] {
			return nil, fmt.Errorf("SOURCE_DUPLICATE: %s", src.Path)
		}
		sourcePaths[src.Path] = true
		if sensitiveSourcePath(src.Path) {
			return nil, fmt.Errorf("SOURCE_DENIED: sensitive or generated path %s", src.Path)
		}
		if filepath.IsAbs(src.Path) {
			return nil, fmt.Errorf("SOURCE_PATH_INVALID: source path must be relative to .docforge")
		}
		resolved := filepath.Clean(filepath.Join(docDir, filepath.FromSlash(src.Path)))
		if !pf.Settings.AllowExternalSources && !within(root, resolved) {
			diagnostics = append(diagnostics, "SOURCE_PATH_ESCAPE: "+src.ID)
			continue
		}
		canonical, pathErr := filepath.EvalSymlinks(resolved)
		if os.IsNotExist(pathErr) {
			diagnostics = append(diagnostics, "SOURCE_MISSING: "+src.ID)
			continue
		}
		if pathErr != nil {
			return nil, fmt.Errorf("source %s cannot be checked: %w", src.ID, pathErr)
		}
		if !pf.Settings.AllowExternalSources && !within(root, canonical) {
			diagnostics = append(diagnostics, "SOURCE_PATH_ESCAPE: "+src.ID)
		}
	}

	docs := map[string]string{}
	parsedDocs := map[string]document.Document{}
	for _, kind := range []string{"PRD", "TDD", "INFRA", "TASKS", "QC"} {
		path := filepath.Join(docDir, kind+".md")
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			diagnostics = append(diagnostics, kind+": document path must be a regular file")
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		parsed, err := document.Parse(kind, data)
		if err != nil {
			diagnostics = append(diagnostics, kind+": "+err.Error())
			continue
		}
		docs[kind] = document.WithoutFencedCode(string(data))
		parsedDocs[kind] = parsed
		for _, id := range parsed.Entities {
			if previous, exists := declared[id]; exists {
				diagnostics = append(diagnostics, fmt.Sprintf("ID_DUPLICATE: %s in %s and %s", id, previous, kind))
			} else {
				declared[id] = kind
			}
		}
		for _, match := range acID.FindAllStringSubmatch(docs[kind], -1) {
			if previous, exists := declared[match[1]]; exists {
				diagnostics = append(diagnostics, fmt.Sprintf("ID_DUPLICATE: %s in %s and %s", match[1], previous, kind))
			} else {
				declared[match[1]] = kind
			}
		}
	}
	acceptanceOwners := map[string]string{}
	if prd, ok := docs["PRD"]; ok {
		for _, block := range traceBlocks(prd) {
			if !acceptanceRequirementID.MatchString(block[0]) {
				continue
			}
			for _, match := range acID.FindAllStringSubmatch(block[1], -1) {
				acceptanceOwners[match[1]] = block[0]
			}
		}
	}
	for kind, parsed := range parsedDocs {
		entityFields := document.EntityFields(parsed.Body)
		entitySections := document.EntitySections(parsed.Body)
		for entity, fields := range entityFields {
			prefix := strings.SplitN(entity, "-", 2)[0]
			for _, field := range document.RequiredEntityFields(prefix) {
				if field != "Depends On" && unresolvedRequiredValue(fields[field]) {
					diagnostics = append(diagnostics, fmt.Sprintf("FIELD_UNRESOLVED: %s %s %s", entity, field, kind))
				}
			}
			if (prefix == "NFR" || prefix == "BR") && fields["Testability"] == "EXEMPT" && unresolvedRequiredValue(fields["Exemption Reason"]) {
				diagnostics = append(diagnostics, fmt.Sprintf("FIELD_UNRESOLVED: %s Exemption Reason %s", entity, kind))
			}
			if prefix == "DEV" && !hasTaskLink(fields) {
				diagnostics = append(diagnostics, fmt.Sprintf("DEV_LINK_REQUIRED: %s must link a requirement, design, or environment", entity))
			}
			for _, requiredSection := range document.RequiredEntitySections(prefix, fields) {
				content := strings.TrimSpace(entitySections[entity][requiredSection])
				if content == "" {
					diagnostics = append(diagnostics, fmt.Sprintf("ENTITY_CONTENT_MISSING: %s %s", entity, requiredSection))
				} else if unresolvedRequiredValue(content) && !(prefix == "TC" && (requiredSection == "Actual Result" || requiredSection == "Execution Record")) {
					diagnostics = append(diagnostics, fmt.Sprintf("ENTITY_CONTENT_UNRESOLVED: %s %s", entity, requiredSection))
				}
				if requiredSection == "Acceptance Criteria" {
					criteria := acLine.FindAllStringSubmatch(document.WithoutFencedCode(content), -1)
					if len(criteria) == 0 {
						diagnostics = append(diagnostics, fmt.Sprintf("AC_REQUIRED: %s Acceptance Criteria must contain at least one AC ID", entity))
					}
					for _, criterion := range criteria {
						if unresolvedRequiredValue(criterion[2]) {
							diagnostics = append(diagnostics, fmt.Sprintf("AC_CONTENT_UNRESOLVED: %s %s", entity, criterion[1]))
						}
					}
				}
			}
			for _, field := range []string{"Requirements", "Acceptance Criteria", "Design", "Environment", "Depends On", "Cases", "Source"} {
				targetPrefixes := referenceTargetPrefixes(field)
				if len(targetPrefixes) == 0 {
					continue
				}
				for _, id := range tokenID.FindAllString(fields[field], -1) {
					if !hasPrefix(targetPrefixes, id) {
						diagnostics = append(diagnostics, fmt.Sprintf("REFERENCE_KIND_INVALID: %s %s.%s -> %s", kind, entity, field, id))
						continue
					}
					if _, ok := declared[id]; !ok {
						diagnostics = append(diagnostics, fmt.Sprintf("REFERENCE_MISSING: %s %s.%s -> %s", kind, entity, field, id))
					}
					if field == "Acceptance Criteria" && kind == "QC" {
						owner := acceptanceOwners[id]
						linked := tokenID.FindAllString(fields["Requirements"], -1)
						if owner != "" && !containsID(linked, owner) {
							diagnostics = append(diagnostics, fmt.Sprintf("AC_OWNER_INVALID: %s -> %s belongs to %s", entity, id, owner))
						}
					}
				}
			}
		}
	}
	sort.Strings(diagnostics)
	return diagnostics, nil
}

func unresolvedRequiredValue(value string) bool {
	value = strings.TrimSpace(value)
	return value == "" || value == "—" || strings.EqualFold(value, "TBD") || strings.Contains(value, "{{")
}

func hasTaskLink(fields map[string]string) bool {
	for _, field := range []string{"Requirements", "Design", "Environment"} {
		if len(tokenID.FindAllString(fields[field], -1)) > 0 {
			return true
		}
	}
	return false
}

func referenceTargetPrefixes(field string) []string {
	switch field {
	case "Requirements":
		return []string{"FR", "NFR", "BR"}
	case "Acceptance Criteria":
		return []string{"AC"}
	case "Design":
		return []string{"DES"}
	case "Environment":
		return []string{"ENV"}
	case "Depends On":
		return []string{"DEV"}
	case "Cases":
		return []string{"TC"}
	case "Source":
		return []string{"SRC"}
	default:
		return nil
	}
}

func hasPrefix(allowed []string, id string) bool {
	prefix := strings.SplitN(id, "-", 2)[0]
	for _, candidate := range allowed {
		if candidate == prefix {
			return true
		}
	}
	return false
}

func containsID(ids []string, target string) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func sensitiveSourcePath(source string) bool {
	clean := filepath.Clean(filepath.FromSlash(source))
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		lower := strings.ToLower(part)
		if lower == ".git" || lower == "build" || lower == "node_modules" || lower == ".env" || strings.HasPrefix(lower, ".env.") || lower == "id_rsa" || lower == "id_ed25519" {
			return true
		}
	}
	ext := strings.ToLower(filepath.Ext(clean))
	return ext == ".pem" || ext == ".key" || ext == ".p12" || ext == ".pfx"
}

func hasValue(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}
