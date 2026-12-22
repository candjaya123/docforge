package qc

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"docforge/internal/document"
	"docforge/internal/platform"
)

var sourceFingerprintRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

// CaseSourceFingerprint returns a stable hash of an execution case's linked
// requirements and acceptance criteria from a saved PRD document.
func CaseSourceFingerprint(prd []byte, requirements, acceptance []string) (string, error) {
	parsed, err := document.Parse("PRD", prd)
	if err != nil {
		return "", err
	}
	return caseSourceFingerprint(parsed.Body, requirements, acceptance)
}

// caseSourceFingerprint binds an execution record to just the linked PRD
// requirements and acceptance criteria. Editing a different AC therefore
// leaves this case's evidence current.
func caseSourceFingerprint(prd []byte, requirements, acceptance []string) (string, error) {
	clean := document.WithoutFencedCode(string(prd))
	entityBlocks := make(map[string]string)
	for _, match := range blocks(clean) {
		entityBlocks[match[0]] = match[1]
	}
	reqIDs := append([]string(nil), requirements...)
	acIDs := append([]string(nil), acceptance...)
	sort.Strings(reqIDs)
	sort.Strings(acIDs)
	var canonical strings.Builder
	for _, id := range reqIDs {
		block, ok := entityBlocks[id]
		if !ok {
			return "", fmt.Errorf("QC_SOURCE_MISSING: requirement %s is no longer present", id)
		}
		canonical.WriteString("requirement:")
		canonical.WriteString(id)
		canonical.WriteByte('\n')
		canonical.WriteString(stripAcceptanceSection(block))
		canonical.WriteByte('\n')
	}
	for _, id := range acIDs {
		var acceptanceText string
		owned := false
		for _, reqID := range reqIDs {
			if strings.Contains(entityBlocks[reqID], "- "+id+":") {
				owned = true
				acceptanceText = acceptanceBlock(entityBlocks[reqID], id)
				break
			}
		}
		if !owned || acceptanceText == "" {
			return "", fmt.Errorf("QC_SOURCE_OWNER_CHANGED: acceptance criterion %s is no longer owned by a linked requirement", id)
		}
		canonical.WriteString("acceptance:")
		canonical.WriteString(id)
		canonical.WriteByte('\n')
		canonical.WriteString(acceptanceText)
		canonical.WriteByte('\n')
	}
	return platform.Hash([]byte(canonical.String())), nil
}

func stripAcceptanceSection(block string) string {
	lines := strings.Split(block, "\n")
	filtered := make([]string, 0, len(lines))
	inAcceptance := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "#### Acceptance Criteria" {
			inAcceptance = true
			continue
		}
		if inAcceptance && strings.HasPrefix(trimmed, "#### ") {
			inAcceptance = false
		}
		if !inAcceptance {
			filtered = append(filtered, line)
		}
	}
	return strings.TrimSpace(strings.Join(filtered, "\n"))
}

func acceptanceBlock(requirement, id string) string {
	lines := strings.Split(requirement, "\n")
	var selected []string
	for index, line := range lines {
		if strings.HasPrefix(line, "- "+id+":") {
			selected = append(selected, line)
			for _, continuation := range lines[index+1:] {
				trimmed := strings.TrimSpace(continuation)
				if strings.HasPrefix(trimmed, "- AC-") || strings.HasPrefix(trimmed, "#") {
					break
				}
				selected = append(selected, continuation)
			}
			break
		}
	}
	return strings.TrimSpace(strings.Join(selected, "\n"))
}
