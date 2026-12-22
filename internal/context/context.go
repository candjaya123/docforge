package context

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"docforge/internal/document"
)

var secretLike = regexp.MustCompile(`(?i)(AKIA[0-9A-Z]{16}|(?:api[_-]?key|secret|password)\s*[:=]\s*["']?[^\s"']{8,})`)
var bearerToken = regexp.MustCompile(`(?i)(Bearer\s+)[A-Za-z0-9._~+/-]{16,}={0,2}`)
var privateKey = regexp.MustCompile(`(?is)-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----.*?-----END (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`)
var sourceBlock = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — [^\n]+`)

func Read(root, scope string) (string, error) {
	if strings.TrimSpace(scope) == "" {
		return "", fmt.Errorf("scope required")
	}
	if scope != "PROJECT" && !strings.HasPrefix(scope, "MODULE:") && !strings.HasPrefix(scope, "FEATURE:") && !strings.HasPrefix(scope, "FR-") && !strings.HasPrefix(scope, "NFR-") && !strings.HasPrefix(scope, "BR-") && !strings.HasPrefix(scope, "AC-") && !strings.HasPrefix(scope, "DES-") && !strings.HasPrefix(scope, "ENV-") && !strings.HasPrefix(scope, "SVC-") && !strings.HasPrefix(scope, "ACC-") && !strings.HasPrefix(scope, "DEV-") && !strings.HasPrefix(scope, "TC-") {
		return "", fmt.Errorf("unsupported scope %q", scope)
	}

	docDir := filepath.Join(root, ".docforge")
	dirInfo, err := os.Lstat(docDir)
	if err != nil {
		return "", err
	}
	if !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("unsafe .docforge directory")
	}
	var out strings.Builder
	for _, kind := range []string{"PRD", "TDD", "INFRA", "TASKS", "QC"} {
		path := filepath.Join(docDir, kind+".md")
		info, statErr := os.Lstat(path)
		if os.IsNotExist(statErr) {
			continue
		}
		if statErr != nil {
			return "", statErr
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("unsafe %s document path", kind)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		parsed, err := document.Parse(kind, raw)
		if err != nil {
			return "", fmt.Errorf("%s: %w", kind, err)
		}
		content := string(raw)
		if scope != "PROJECT" {
			content, err = selectScope(content, parsed.Entities, scope)
			if err != nil {
				return "", err
			}
			if content == "" {
				continue
			}
		}
		content = redact(content)
		fmt.Fprintf(&out, "## %s (%s)\n%s\n", kind, parsed.Status, content)
	}
	if out.Len() == 0 {
		return "", fmt.Errorf("no documents found for scope %s", scope)
	}
	return out.String(), nil
}

func selectScope(content string, entities []string, scope string) (string, error) {
	if strings.HasPrefix(scope, "MODULE:") || strings.HasPrefix(scope, "FEATURE:") {
		value := strings.TrimSpace(strings.SplitN(scope, ":", 2)[1])
		if value == "" {
			return "", fmt.Errorf("scope value is required")
		}
		return matchingEntityBlocks(content, value), nil
	}
	known := false
	for _, id := range entities {
		if id == scope {
			known = true
			break
		}
	}
	if !known {
		return "", fmt.Errorf("unknown entity ID %s", scope)
	}
	for _, block := range entityBlocks(content) {
		if strings.HasPrefix(block, "### "+scope+" — ") {
			return block, nil
		}
	}
	return "", nil
}

func matchingEntityBlocks(content, value string) string {
	var matches []string
	for _, block := range entityBlocks(content) {
		if strings.Contains(block, value) {
			matches = append(matches, block)
		}
	}
	return strings.Join(matches, "\n\n")
}

func entityBlocks(content string) []string {
	content = document.WithoutFencedCode(content)
	locations := sourceBlock.FindAllStringIndex(content, -1)
	blocks := make([]string, 0, len(locations))
	for i, location := range locations {
		end := len(content)
		if i+1 < len(locations) {
			end = locations[i+1][0]
		}
		blocks = append(blocks, strings.TrimSpace(content[location[0]:end]))
	}
	return blocks
}

func redact(content string) string {
	content = secretLike.ReplaceAllString(content, "[REDACTED]")
	content = bearerToken.ReplaceAllString(content, "${1}[REDACTED]")
	content = privateKey.ReplaceAllString(content, "[REDACTED PRIVATE KEY]")
	return content
}
