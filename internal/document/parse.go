package document

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"gopkg.in/yaml.v3"
)

type Document struct {
	Kind                         string
	Status                       string
	Revision                     int
	Body                         []byte
	Entities                     []string
	Approval                     *Approval
	DependencyFingerprints       map[string]string
	DependencyFingerprintVersion int
}

type Approval struct {
	Algorithm   string `yaml:"algorithm"`
	Actor       string `yaml:"actor"`
	ApprovedAt  string `yaml:"approved_at"`
	Scope       string `yaml:"scope"`
	ContentHash string `yaml:"content_hash"`
}

var entityHeading = regexp.MustCompile(`^([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — .+$`)
var idShape = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}$`)
var entityHeadingLine = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — ([^\n]+)`)
var entityField = regexp.MustCompile(`(?m)^- ([A-Za-z][A-Za-z ]*): (.*)$`)
var acceptanceID = regexp.MustCompile(`(?m)^- (AC-[A-Z][A-Z0-9]*-[0-9]{3}):`)
var fingerprintHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

type frontMatter struct {
	SchemaVersion                int               `yaml:"schema_version"`
	Document                     string            `yaml:"document"`
	Status                       string            `yaml:"status"`
	Revision                     int               `yaml:"revision"`
	Approval                     *Approval         `yaml:"approval"`
	DependencyFingerprints       map[string]string `yaml:"dependency_fingerprints"`
	DependencyFingerprintVersion int               `yaml:"dependency_fingerprint_version"`
}

func Parse(expected string, data []byte) (Document, error) {
	if len(data) == 0 || len(data) > 8<<20 {
		return Document{}, fmt.Errorf("document size must be between 1 byte and 8 MiB")
	}
	if bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) || bytes.Contains(data, []byte{0}) {
		return Document{}, fmt.Errorf("document contains BOM or NUL")
	}
	normalized := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(normalized, []byte("---\n")) {
		return Document{}, fmt.Errorf("FRONTMATTER_MALFORMED: opening delimiter missing")
	}
	tail := normalized[4:]
	offset := bytes.Index(tail, []byte("\n---\n"))
	if offset < 0 {
		return Document{}, fmt.Errorf("FRONTMATTER_MALFORMED: closing delimiter missing")
	}
	var fm frontMatter
	decoder := yaml.NewDecoder(bytes.NewReader(tail[:offset]))
	decoder.KnownFields(true)
	if err := decoder.Decode(&fm); err != nil {
		return Document{}, fmt.Errorf("FRONTMATTER_MALFORMED: %w", err)
	}
	if fm.SchemaVersion != 1 {
		return Document{}, fmt.Errorf("SCHEMA_UNSUPPORTED: got %d", fm.SchemaVersion)
	}
	if fm.Document != expected {
		return Document{}, fmt.Errorf("DOCUMENT_KIND: expected %s, got %s", expected, fm.Document)
	}
	if fm.Status != "DRAFT" && fm.Status != "IN_REVIEW" && fm.Status != "APPROVED" {
		return Document{}, fmt.Errorf("STATUS_INVALID: %s", fm.Status)
	}
	if fm.Revision < 1 {
		return Document{}, fmt.Errorf("REVISION_INVALID")
	}
	body := tail[offset+5:]
	if fm.Status == "APPROVED" {
		if fm.Approval == nil || fm.Approval.Algorithm == "" || fm.Approval.Actor == "" || fm.Approval.Scope == "" || fm.Approval.ApprovedAt == "" {
			return Document{}, fmt.Errorf("APPROVAL_MISSING: algorithm, actor, time, scope and content hash are required")
		}
		if fm.Approval.Algorithm != "sha256-v1" {
			return Document{}, fmt.Errorf("APPROVAL_ALGORITHM_UNSUPPORTED: %s", fm.Approval.Algorithm)
		}
		approvedAt, err := time.Parse(time.RFC3339, fm.Approval.ApprovedAt)
		_, offset := approvedAt.Zone()
		if err != nil || offset != 0 {
			return Document{}, fmt.Errorf("APPROVAL_TIME_INVALID")
		}
		if expected == "QC" && fm.Approval.Scope != "QC_PLAN" {
			return Document{}, fmt.Errorf("APPROVAL_SCOPE_INVALID: QC requires QC_PLAN")
		}
		if fm.Approval.ContentHash != ApprovalHashFor(expected, fm.Approval.Scope, body) {
			return Document{}, fmt.Errorf("APPROVAL_STALE: approved content hash does not match")
		}
	} else if fm.Approval != nil {
		return Document{}, fmt.Errorf("APPROVAL_INVALID: only APPROVED documents may contain approval metadata")
	}
	if len(fm.DependencyFingerprints) > 0 && fm.DependencyFingerprintVersion != 1 {
		return Document{}, fmt.Errorf("DEPENDENCY_VERSION_UNSUPPORTED: got %d", fm.DependencyFingerprintVersion)
	}
	if len(fm.DependencyFingerprints) == 0 && fm.DependencyFingerprintVersion != 0 {
		return Document{}, fmt.Errorf("DEPENDENCY_VERSION_INVALID: fingerprints are missing")
	}
	for source, fingerprint := range fm.DependencyFingerprints {
		if (source != "PRD" && !idShape.MatchString(source)) || !fingerprintHash.MatchString(fingerprint) {
			return Document{}, fmt.Errorf("DEPENDENCY_FINGERPRINT_INVALID: %s", source)
		}
	}
	root := goldmark.DefaultParser().Parse(text.NewReader(body))
	wantH1 := map[string]string{"PRD": "Product Requirements Document", "TDD": "Technical Design Document", "INFRA": "Infrastructure Document", "TASKS": "Development Tasks", "QC": "Quality Control Plan"}[expected]
	if wantH1 == "" {
		return Document{}, fmt.Errorf("DOCUMENT_KIND: unknown kind %s", expected)
	}
	var h1 string
	var entities []string
	seen := map[string]bool{}
	var section = map[string]bool{}
	currentSection := ""
	if err := ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		value := strings.TrimSpace(string(h.Text(body)))
		if h.Level == 1 {
			h1 = value
		}
		if h.Level == 2 {
			currentSection = value
			section[value] = true
		}
		if h.Level == 3 {
			match := entityHeading.FindStringSubmatch(value)
			if match != nil {
				prefix := strings.SplitN(match[1], "-", 2)[0]
				if !allowedEntity(expected, prefix) {
					return ast.WalkStop, fmt.Errorf("ID_INVALID_KIND: %s does not belong in %s", match[1], expected)
				}
				if expectedSection := entitySection(expected, prefix); currentSection != expectedSection {
					return ast.WalkStop, fmt.Errorf("ENTITY_SECTION_INVALID: %s belongs under %s", match[1], expectedSection)
				}
				if seen[match[1]] {
					return ast.WalkStop, fmt.Errorf("ID_DUPLICATE: %s", match[1])
				}
				seen[match[1]] = true
				entities = append(entities, match[1])
			} else if strings.Contains(value, " — ") {
				return ast.WalkStop, fmt.Errorf("ID_INVALID: %s", value)
			}
		}
		return ast.WalkContinue, nil
	}); err != nil {
		return Document{}, err
	}
	if h1 != wantH1 {
		return Document{}, fmt.Errorf("HEADING_INVALID: expected # %s", wantH1)
	}
	required := map[string][]string{"PRD": {"Context", "Scope"}, "TDD": {"Technical Context", "Design Decisions"}, "INFRA": {"Environments"}, "TASKS": {"Work Items"}, "QC": {"Test Cases"}}[expected]
	for _, heading := range required {
		if !section[heading] {
			return Document{}, fmt.Errorf("SECTION_MISSING: %s", heading)
		}
	}
	if err := validateEntityFields(expected, body); err != nil {
		return Document{}, err
	}
	if expected == "PRD" {
		acceptanceSeen := map[string]bool{}
		for _, match := range acceptanceID.FindAllStringSubmatch(WithoutFencedCode(string(body)), -1) {
			if acceptanceSeen[match[1]] {
				return Document{}, fmt.Errorf("ID_DUPLICATE: %s", match[1])
			}
			acceptanceSeen[match[1]] = true
		}
	}
	return Document{Kind: fm.Document, Status: fm.Status, Revision: fm.Revision, Body: append([]byte(nil), body...), Entities: entities, Approval: fm.Approval, DependencyFingerprints: fm.DependencyFingerprints, DependencyFingerprintVersion: fm.DependencyFingerprintVersion}, nil
}

func entitySection(kind, prefix string) string {
	return map[string]map[string]string{
		"PRD":   {"FR": "Functional Requirements", "NFR": "Nonfunctional Requirements", "BR": "Business Rules", "Q": "Risks and Open Questions"},
		"TDD":   {"DES": "Design Decisions"},
		"INFRA": {"ENV": "Environments", "SVC": "Services", "ACC": "Access"},
		"TASKS": {"DEV": "Work Items"},
		"QC":    {"TC": "Test Cases", "DEF": "Findings"},
	}[kind][prefix]
}

func allowedEntity(kind, prefix string) bool {
	allowed := map[string][]string{
		"PRD":   {"FR", "NFR", "BR", "Q"},
		"TDD":   {"DES"},
		"INFRA": {"ENV", "SVC", "ACC"},
		"TASKS": {"DEV"},
		"QC":    {"TC", "DEF"},
	}[kind]
	for _, candidate := range allowed {
		if candidate == prefix {
			return true
		}
	}
	return false
}

func validateEntityFields(kind string, body []byte) error {
	clean := WithoutFencedCode(string(body))
	locations := entityHeadingLine.FindAllStringSubmatchIndex(clean, -1)
	for i, location := range locations {
		id := clean[location[2]:location[3]]
		prefix := strings.SplitN(id, "-", 2)[0]
		end := len(clean)
		if i+1 < len(locations) {
			end = locations[i+1][0]
		}
		block := clean[location[1]:end]
		metadata := block
		if sectionStart := strings.Index(metadata, "\n#### "); sectionStart >= 0 {
			metadata = metadata[:sectionStart]
		}
		fields := make(map[string]string)
		for _, match := range entityField.FindAllStringSubmatch(metadata, -1) {
			key, value := match[1], strings.TrimSpace(match[2])
			if !knownEntityField(prefix, key) {
				return fmt.Errorf("FIELD_UNKNOWN: %s %s", id, match[1])
			}
			if _, exists := fields[key]; exists {
				return fmt.Errorf("FIELD_DUPLICATE: %s %s", id, key)
			}
			if value == "" {
				return fmt.Errorf("FIELD_EMPTY: %s %s", id, key)
			}
			fields[key] = value
		}
		for _, required := range RequiredEntityFields(prefix) {
			if _, exists := fields[required]; !exists {
				return fmt.Errorf("FIELD_REQUIRED: %s %s", id, required)
			}
		}
		if (prefix == "NFR" || prefix == "BR") && fields["Testability"] == "EXEMPT" {
			if _, exists := fields["Exemption Reason"]; !exists {
				return fmt.Errorf("FIELD_REQUIRED: %s Exemption Reason", id)
			}
		}
		for _, match := range entityField.FindAllStringSubmatch(block, -1) {
			key, value := match[1], strings.TrimSpace(match[2])
			allowed := entityFieldValues(prefix, key)
			if len(allowed) == 0 || value == "" || value == "—" {
				continue
			}
			values := []string{value}
			if key == "Type" {
				values = strings.Split(value, ",")
			}
			for _, candidate := range values {
				candidate = strings.TrimSpace(candidate)
				valid := false
				for _, option := range allowed {
					if candidate == option {
						valid = true
						break
					}
				}
				if !valid {
					return fmt.Errorf("FIELD_ENUM_INVALID: %s %s=%q", id, key, candidate)
				}
			}
		}
	}
	return nil
}

func RequiredEntityFields(prefix string) []string {
	return map[string][]string{
		"FR":  {"Status", "Priority", "Source", "Actor"},
		"NFR": {"Status", "Priority", "Source", "Testability"},
		"BR":  {"Status", "Priority", "Source", "Testability"},
		"Q":   {"Status", "Owner"},
		"DES": {"Status", "Requirements"},
		"ENV": {"State", "Source"},
		"SVC": {"State", "Environment", "Source"},
		"ACC": {"State", "Environment", "Role", "Secret Alias"},
		"DEV": {"Status", "Priority", "Requirements", "Design", "Environment", "Depends On"},
		"TC":  {"Requirements", "Acceptance Criteria", "Type", "Priority", "Execution", "Status"},
		"DEF": {"Status", "Cases", "Requirements"},
	}[prefix]
}

// EntitySections returns H4 prose sections scoped to each H3 entity. Heading-like
// content inside fenced code is ignored so examples cannot satisfy the contract.
func EntitySections(body []byte) map[string]map[string]string {
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	sections := make(map[string]map[string]string)
	entityHeading := regexp.MustCompile(`^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — .+$`)
	sectionHeading := regexp.MustCompile(`^####\s+(.+?)\s*#*\s*$`)
	var entity, section string
	var content []string
	var fence byte
	fenceLength := 0
	flush := func() {
		if entity == "" || section == "" {
			content = nil
			return
		}
		if sections[entity] == nil {
			sections[entity] = make(map[string]string)
		}
		sections[entity][section] = strings.TrimSpace(strings.Join(content, "\n"))
		content = nil
	}
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if fence != 0 {
			if section != "" {
				content = append(content, line)
			}
			count := 0
			for count < len(trimmed) && trimmed[count] == fence {
				count++
			}
			if indent <= 3 && count >= fenceLength && strings.TrimSpace(trimmed[count:]) == "" {
				fence = 0
				fenceLength = 0
			}
			continue
		}
		if indent <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			count := 0
			for count < len(trimmed) && trimmed[count] == trimmed[0] {
				count++
			}
			if count >= 3 {
				if section != "" {
					content = append(content, line)
				}
				fence, fenceLength = trimmed[0], count
				continue
			}
		}
		if match := entityHeading.FindStringSubmatch(line); match != nil {
			flush()
			entity, section = match[1], ""
			continue
		}
		if strings.HasPrefix(trimmed, "#") && len(trimmed) > 0 {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			if level <= 3 && (level == len(trimmed) || trimmed[level] == ' ') {
				flush()
				entity, section = "", ""
				continue
			}
		}
		if match := sectionHeading.FindStringSubmatch(line); match != nil {
			flush()
			if entity != "" {
				section = strings.TrimSpace(match[1])
			}
			continue
		}
		if section != "" {
			content = append(content, line)
		}
	}
	flush()
	return sections
}

// RequiredEntitySections lists the content sections needed for the entity's
// current state. Validation reports missing or unresolved prose as readiness gaps.
func RequiredEntitySections(prefix string, fields map[string]string) []string {
	switch prefix {
	case "FR":
		sections := []string{"Description"}
		if fields["Status"] == "CONFIRMED" {
			sections = append(sections, "Acceptance Criteria")
		}
		if fields["Status"] == "RETIRED" {
			sections = append(sections, "Retired Reason")
		}
		return sections
	case "NFR", "BR":
		sections := []string{"Description"}
		if fields["Status"] == "CONFIRMED" && fields["Testability"] == "TESTABLE" {
			sections = append(sections, "Acceptance Criteria")
		}
		if fields["Status"] == "RETIRED" {
			sections = append(sections, "Retired Reason")
		}
		return sections
	case "Q":
		sections := []string{"Question"}
		if fields["Status"] == "RESOLVED" {
			sections = append(sections, "Resolution")
		}
		return sections
	case "DES":
		return []string{"Decision", "Rationale", "Trade-offs"}
	case "ENV":
		return []string{"Purpose"}
	case "SVC":
		return []string{"Service"}
	case "ACC":
		return []string{"Access Prerequisites"}
	case "DEV":
		sections := []string{"Scope", "Definition of Done"}
		if fields["Status"] == "BLOCKED" {
			sections = append(sections, "Blocker")
		}
		return sections
	case "TC":
		return []string{"Preconditions", "Test Data", "Test Steps", "Expected Result", "Actual Result", "Execution Record"}
	case "DEF":
		sections := []string{"Observation"}
		if fields["Status"] == "RESOLVED" {
			sections = append(sections, "Resolution")
		}
		return sections
	default:
		return nil
	}
}

// EntityFields returns the validated top-level metadata for each entity.
func EntityFields(body []byte) map[string]map[string]string {
	clean := WithoutFencedCode(string(body))
	locations := entityHeadingLine.FindAllStringSubmatchIndex(clean, -1)
	result := make(map[string]map[string]string, len(locations))
	for index, location := range locations {
		id := clean[location[2]:location[3]]
		end := len(clean)
		if index+1 < len(locations) {
			end = locations[index+1][0]
		}
		block := clean[location[1]:end]
		if sectionStart := strings.Index(block, "\n#### "); sectionStart >= 0 {
			block = block[:sectionStart]
		}
		fields := make(map[string]string)
		for _, match := range entityField.FindAllStringSubmatch(block, -1) {
			fields[match[1]] = strings.TrimSpace(match[2])
		}
		result[id] = fields
	}
	return result
}

// EntityReferences returns linked entity IDs declared in top-level metadata.
func EntityReferences(body []byte) map[string][]string {
	fields := EntityFields(body)
	out := make(map[string][]string, len(fields))
	seenID := regexp.MustCompile(`[A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}`)
	for entityID, metadata := range fields {
		seen := make(map[string]bool)
		for _, key := range []string{"Requirements", "Acceptance Criteria", "Design", "Environment", "Depends On", "Cases"} {
			for _, ref := range seenID.FindAllString(metadata[key], -1) {
				if !seen[ref] {
					seen[ref] = true
					out[entityID] = append(out[entityID], ref)
				}
			}
		}
	}
	return out
}

func KindForEntityID(entityID string) string {
	prefix := strings.SplitN(entityID, "-", 2)[0]
	switch prefix {
	case "FR", "NFR", "BR", "Q":
		return "PRD"
	case "DES":
		return "TDD"
	case "ENV", "SVC", "ACC":
		return "INFRA"
	case "DEV":
		return "TASKS"
	case "TC", "DEF":
		return "QC"
	default:
		return ""
	}
}

// EntityFingerprint hashes one entity block, ending before the next H1-H3.
func EntityFingerprint(body []byte, entityID string) (string, bool) {
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	start := -1
	var fence byte
	fenceLength := 0
	for index, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if fence != 0 {
			count := 0
			for count < len(trimmed) && trimmed[count] == fence {
				count++
			}
			if indent <= 3 && count >= fenceLength && strings.TrimSpace(trimmed[count:]) == "" {
				fence, fenceLength = 0, 0
			}
			continue
		}
		if indent <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			marker := trimmed[0]
			count := 0
			for count < len(trimmed) && trimmed[count] == marker {
				count++
			}
			if count >= 3 {
				fence, fenceLength = marker, count
				continue
			}
		}
		if strings.HasPrefix(trimmed, "#") {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			if level <= 3 && level < len(trimmed) && trimmed[level] == ' ' {
				if start >= 0 {
					return ApprovalHash([]byte(strings.Join(lines[start:index], "\n"))), true
				}
				match := entityHeadingLine.FindStringSubmatch(line)
				if len(match) > 1 && match[1] == entityID {
					start = index
				}
			}
		}
	}
	if start < 0 {
		return "", false
	}
	return ApprovalHash([]byte(strings.Join(lines[start:], "\n"))), true
}

func knownEntityField(prefix, field string) bool {
	fields := map[string][]string{
		"FR":  {"Status", "Priority", "Source", "Actor"},
		"NFR": {"Status", "Priority", "Source", "Actor", "Testability", "Exemption Reason"},
		"BR":  {"Status", "Priority", "Source", "Actor", "Testability", "Exemption Reason"},
		"Q":   {"Status", "Owner", "Source"},
		"DES": {"Status", "Requirements"},
		"ENV": {"State", "Source"},
		"SVC": {"State", "Environment", "Source"},
		"ACC": {"State", "Environment", "Role", "Secret Alias", "Source"},
		"DEV": {"Status", "Priority", "Requirements", "Design", "Environment", "Depends On", "Cases"},
		"TC":  {"Requirements", "Acceptance Criteria", "Type", "Priority", "Execution", "Status"},
		"DEF": {"Status", "Priority", "Requirements", "Cases", "Owner", "Source"},
	}[prefix]
	for _, allowed := range fields {
		if field == allowed {
			return true
		}
	}
	return false
}

func entityFieldValues(prefix, field string) []string {
	if field == "Priority" {
		if prefix == "DEV" || prefix == "TC" {
			return []string{"CRITICAL", "HIGH", "MEDIUM", "LOW"}
		}
		return []string{"MUST", "SHOULD", "COULD"}
	}
	switch field {
	case "Status":
		switch prefix {
		case "FR", "NFR", "BR", "DES":
			return []string{"PROPOSED", "CONFIRMED", "RETIRED"}
		case "Q":
			return []string{"OPEN", "RESOLVED"}
		case "DEV":
			return []string{"TODO", "IN_PROGRESS", "BLOCKED", "DONE", "CANCELLED"}
		case "TC":
			return []string{"NOT_TESTED", "IN_PROGRESS", "PASS", "FAIL", "BLOCKED", "SKIPPED", "NEEDS_REVIEW", "NOT_APPLICABLE"}
		}
	case "State":
		if prefix == "ENV" || prefix == "SVC" || prefix == "ACC" {
			return []string{"PLANNED", "OBSERVED", "VERIFIED"}
		}
	case "Execution":
		if prefix == "TC" {
			return []string{"MANUAL", "AUTOMATED", "MANUAL_OR_AUTOMATED"}
		}
	case "Testability":
		if prefix == "NFR" || prefix == "BR" {
			return []string{"TESTABLE", "EXEMPT"}
		}
	case "Type":
		if prefix == "TC" {
			return []string{"FUNCTIONAL", "NONFUNCTIONAL", "POSITIVE", "NEGATIVE", "SECURITY", "INTEGRATION", "REGRESSION"}
		}
	}
	return nil
}

func ApprovalHash(body []byte) string { h := sha256.Sum256(body); return hex.EncodeToString(h[:]) }

// WithoutFencedCode removes Markdown fenced examples before extracting entity
// metadata or references. Text shown as code is never treated as live schema.
func WithoutFencedCode(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	result := make([]string, 0, len(lines))
	var fence byte
	fenceLength := 0
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if indent <= 3 && len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			marker := trimmed[0]
			count := 0
			for count < len(trimmed) && trimmed[count] == marker {
				count++
			}
			if fence == 0 && count >= 3 {
				fence, fenceLength = marker, count
				continue
			}
			if marker == fence && count >= fenceLength && strings.TrimSpace(trimmed[count:]) == "" {
				fence, fenceLength = 0, 0
				continue
			}
		}
		if fence == 0 {
			result = append(result, line)
		}
	}
	return strings.Join(result, "\n")
}

// ApprovalHashFor binds an approval to its declared scope. QC_PLAN covers test
// intent and expected behavior while allowing execution records to change.
func ApprovalHashFor(kind, scope string, body []byte) string {
	if kind != "QC" || scope != "QC_PLAN" {
		return ApprovalHash(body)
	}
	canonical := strings.ReplaceAll(string(body), "\r\n", "\n")
	lines := strings.Split(canonical, "\n")
	var scoped strings.Builder
	inCase := false
	skipResult := false
	for _, line := range lines {
		if strings.HasPrefix(line, "### ") {
			inCase = strings.HasPrefix(line, "### TC-")
			skipResult = false
		}
		if inCase && strings.HasPrefix(line, "#### ") {
			heading := strings.TrimSpace(strings.TrimPrefix(line, "#### "))
			skipResult = heading == "Actual Result" || heading == "Execution Record" || heading == "Previous Result"
		}
		if inCase && (skipResult || strings.HasPrefix(line, "- Status: ")) {
			continue
		}
		scoped.WriteString(line)
		scoped.WriteByte('\n')
	}
	return ApprovalHash([]byte(scoped.String()))
}
