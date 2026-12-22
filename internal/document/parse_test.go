package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAllCanonicalFixtures(t *testing.T) {
	root := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge")
	for _, kind := range []string{"PRD", "TDD", "INFRA", "TASKS", "QC"} {
		t.Run(kind, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(root, kind+".md"))
			if err != nil {
				t.Fatal(err)
			}
			got, err := Parse(kind, data)
			if err != nil {
				t.Fatal(err)
			}
			if got.Kind != kind || got.Status == "" {
				t.Fatalf("unexpected parsed document: %#v", got)
			}
		})
	}
}

func TestParseRejectsMalformedFrontmatterAndWrongKind(t *testing.T) {
	if _, err := Parse("PRD", []byte("---\nschema_version: [\n---\n# nope")); err == nil {
		t.Fatal("expected malformed YAML rejection")
	}
	if _, err := Parse("PRD", []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n")); err == nil {
		t.Fatal("expected kind mismatch rejection")
	}
}

func TestParseAcceptsCRLFAndUnicodeContent(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge", "PRD.md"))
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.ReplaceAll(string(data), "\n", "\r\n"))
	if _, err := Parse("PRD", data); err != nil {
		t.Fatalf("CRLF/Unicode document rejected: %v", err)
	}
}

func TestParseRejectsUnsupportedVersionAndUnsafeDocumentBytes(t *testing.T) {
	unsupported := []byte("---\nschema_version: 2\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n")
	if _, err := Parse("PRD", unsupported); err == nil || !strings.Contains(err.Error(), "SCHEMA_UNSUPPORTED") {
		t.Fatalf("unsupported schema error=%v", err)
	}
	cases := map[string][]byte{
		"empty":     nil,
		"oversized": make([]byte, (8<<20)+1),
		"BOM":       append([]byte{0xef, 0xbb, 0xbf}, unsupported...),
		"NUL":       []byte(strings.Replace(string(unsupported), "Product", "Pro\x00duct", 1)),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse("PRD", data); err == nil {
				t.Fatal("unsafe document input was accepted")
			}
		})
	}
}

func TestParseRejectsDuplicateEntityID(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "skill", "invalid", "PRD-duplicate-id.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Parse("PRD", data)
	if err == nil || !strings.Contains(err.Error(), "ID_DUPLICATE") {
		t.Fatalf("Parse() error = %v; want ID_DUPLICATE", err)
	}
}

func TestParseRejectsUnknownFieldOnEntity(t *testing.T) {
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n\n## Functional Requirements\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Priorty: SHOULD\n")
	if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "FIELD_UNKNOWN: FR-STOCK-001 Priorty") {
		t.Fatalf("Parse() error=%v; want unknown entity field diagnostic", err)
	}
}

func TestParseRejectsMissingCoreEntityField(t *testing.T) {
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n\n## Functional Requirements\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Actor: Warehouse operator\n")
	if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "FIELD_REQUIRED: FR-STOCK-001 Source") {
		t.Fatalf("Parse() error=%v; want missing core field diagnostic", err)
	}
}

func TestParseRequiresEveryDocumentedCoreField(t *testing.T) {
	cases := []struct {
		kind, title, section, entity string
		fields                       []string
	}{
		{"PRD", "Product Requirements Document", "Functional Requirements", "FR-TEST-001", []string{"Status: PROPOSED", "Priority: MUST", "Source: SRC-001", "Actor: User"}},
		{"PRD", "Product Requirements Document", "Nonfunctional Requirements", "NFR-TEST-001", []string{"Status: PROPOSED", "Priority: SHOULD", "Source: SRC-001", "Testability: TESTABLE"}},
		{"PRD", "Product Requirements Document", "Business Rules", "BR-TEST-001", []string{"Status: PROPOSED", "Priority: MUST", "Source: SRC-001", "Testability: TESTABLE"}},
		{"PRD", "Product Requirements Document", "Risks and Open Questions", "Q-TEST-001", []string{"Status: OPEN", "Owner: User"}},
		{"TDD", "Technical Design Document", "Design Decisions", "DES-TEST-001", []string{"Status: PROPOSED", "Requirements: FR-TEST-001"}},
		{"INFRA", "Infrastructure Document", "Environments", "ENV-TEST-001", []string{"State: PLANNED", "Source: SRC-001"}},
		{"INFRA", "Infrastructure Document", "Services", "SVC-TEST-001", []string{"State: PLANNED", "Environment: ENV-TEST-001", "Source: SRC-001"}},
		{"INFRA", "Infrastructure Document", "Access", "ACC-TEST-001", []string{"State: PLANNED", "Environment: ENV-TEST-001", "Role: User", "Secret Alias: QA_USER"}},
		{"TASKS", "Development Tasks", "Work Items", "DEV-TEST-001", []string{"Status: TODO", "Priority: HIGH", "Requirements: FR-TEST-001", "Design: DES-TEST-001", "Environment: ENV-TEST-001", "Depends On: —"}},
		{"QC", "Quality Control Plan", "Test Cases", "TC-TEST-001", []string{"Requirements: FR-TEST-001", "Acceptance Criteria: AC-TEST-001", "Type: FUNCTIONAL", "Priority: HIGH", "Execution: MANUAL", "Status: NOT_TESTED"}},
		{"QC", "Quality Control Plan", "Findings", "DEF-TEST-001", []string{"Status: OPEN", "Cases: TC-TEST-001", "Requirements: FR-TEST-001"}},
	}
	for _, test := range cases {
		for index, field := range test.fields {
			name := test.entity + "/" + strings.SplitN(field, ":", 2)[0]
			t.Run(name, func(t *testing.T) {
				var metadata strings.Builder
				for fieldIndex, item := range test.fields {
					if fieldIndex != index {
						metadata.WriteString("- " + item + "\n")
					}
				}
				baseSections := map[string][]string{
					"PRD": {"Context", "Scope"}, "TDD": {"Technical Context"},
					"INFRA": {"Environments"}, "TASKS": {"Work Items"}, "QC": {"Test Cases"},
				}[test.kind]
				sections := append([]string(nil), baseSections...)
				found := false
				for _, section := range sections {
					found = found || section == test.section
				}
				if !found {
					sections = append(sections, test.section)
				}
				var sectionText strings.Builder
				for _, section := range sections {
					sectionText.WriteString("## " + section + "\n\ncontent\n\n")
				}
				body := "# " + test.title + "\n\n" + sectionText.String() + "### " + test.entity + " — Example\n" + metadata.String()
				data := []byte("---\nschema_version: 1\ndocument: " + test.kind + "\nstatus: DRAFT\nrevision: 1\n---\n" + body)
				fieldName := strings.SplitN(field, ":", 2)[0]
				if _, err := Parse(test.kind, data); err == nil || !strings.Contains(err.Error(), "FIELD_REQUIRED: "+test.entity+" "+fieldName) {
					t.Fatalf("Parse() error=%v; want required %s field diagnostic", err, fieldName)
				}
			})
		}
	}
}

func TestParseRequiresReasonForExemptNFRAndBusinessRule(t *testing.T) {
	for _, entity := range []struct{ section, id string }{
		{"Nonfunctional Requirements", "NFR-TEST-001"},
		{"Business Rules", "BR-TEST-001"},
	} {
		t.Run(entity.id, func(t *testing.T) {
			body := "# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n\n## " + entity.section + "\n\n### " + entity.id + " — Example\n- Status: CONFIRMED\n- Priority: SHOULD\n- Source: SRC-001\n- Testability: EXEMPT\n"
			data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n" + body)
			if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "FIELD_REQUIRED: "+entity.id+" Exemption Reason") {
				t.Fatalf("Parse() error=%v; want required exemption reason", err)
			}
		})
	}
}

func TestEntitySectionsAreScopedAndIgnoreFencedHeadings(t *testing.T) {
	body := []byte("## Functional Requirements\n\n### FR-TEST-001 — One\n#### Description\nFirst description.\n```markdown\n#### Acceptance Criteria\n- AC-TEST-001: fake\n```\n\n#### Acceptance Criteria\n- AC-TEST-001: real\n\n### FR-TEST-002 — Two\n#### Description\nSecond description.\n")
	got := EntitySections(body)
	if got["FR-TEST-001"]["Description"] != "First description.\n```markdown\n#### Acceptance Criteria\n- AC-TEST-001: fake\n```" {
		t.Fatalf("first description=%q", got["FR-TEST-001"]["Description"])
	}
	if got["FR-TEST-001"]["Acceptance Criteria"] != "- AC-TEST-001: real" || got["FR-TEST-002"]["Description"] != "Second description." {
		t.Fatalf("entity sections=%#v", got)
	}
}

func TestEntityFingerprintIncludesOwnCodeAndExcludesNextEntity(t *testing.T) {
	body := []byte("## Design Decisions\n\n### DES-STOCK-001 — Adjust stock\n- Status: PROPOSED\n- Requirements: FR-STOCK-001\n\n#### Decision\n```yaml\nmode: original\n```\n\n### DES-STOCK-002 — Show history\n- Status: PROPOSED\n- Requirements: FR-STOCK-002\n\n#### Decision\nRead history.\n")
	first, ok := EntityFingerprint(body, "DES-STOCK-001")
	if !ok {
		t.Fatal("first entity fingerprint not found")
	}
	secondChanged := []byte(strings.Replace(string(body), "Read history.", "Read saved history.", 1))
	unchangedFirst, ok := EntityFingerprint(secondChanged, "DES-STOCK-001")
	if !ok || unchangedFirst != first {
		t.Fatal("editing the next entity changed the first entity fingerprint")
	}
	codeChanged := []byte(strings.Replace(string(body), "mode: original", "mode: updated", 1))
	changedFirst, ok := EntityFingerprint(codeChanged, "DES-STOCK-001")
	if !ok || changedFirst == first {
		t.Fatal("editing fenced content in the entity did not change its fingerprint")
	}
}

func TestParseAllowsQuestionOwnerField(t *testing.T) {
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n\n## Risks and Open Questions\n\n### Q-ACCESS-001 — Access\n- Status: OPEN\n- Owner: Project owner\n")
	if _, err := Parse("PRD", data); err != nil {
		t.Fatalf("Parse() rejected supported question fields: %v", err)
	}
}

func TestParseRejectsEntityUnderWrongSection(t *testing.T) {
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: warehouse operator\n")
	if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "ENTITY_SECTION_INVALID: FR-STOCK-001 belongs under Functional Requirements") {
		t.Fatalf("Parse() error=%v; want entity placement diagnostic", err)
	}
}

func TestParseRejectsInvalidEntityEnumValues(t *testing.T) {
	cases := []struct {
		kind   string
		entity string
		field  string
	}{
		{"PRD", "FR-TEST-001", "Priority"},
		{"PRD", "NFR-TEST-001", "Testability"},
		{"INFRA", "ENV-TEST-001", "State"},
		{"TASKS", "DEV-TEST-001", "Status"},
		{"QC", "TC-TEST-001", "Execution"},
		{"QC", "TC-TEST-001", "Type"},
	}
	for _, test := range cases {
		t.Run(test.kind+"/"+test.field, func(t *testing.T) {
			title := map[string]string{"PRD": "Product Requirements Document", "INFRA": "Infrastructure Document", "TASKS": "Development Tasks", "QC": "Quality Control Plan"}[test.kind]
			section := map[string]string{"PRD": "Context\nx\n\n## Scope\ny\n\n## Functional Requirements", "INFRA": "Environments", "TASKS": "Work Items", "QC": "Test Cases"}[test.kind]
			if test.entity == "NFR-TEST-001" {
				section = "Context\nx\n\n## Scope\ny\n\n## Nonfunctional Requirements"
			}
			value := map[string]string{"Priority": "INVALID", "State": "INVALID", "Status": "INVALID", "Execution": "INVALID", "Type": "INVALID", "Testability": "INVALID"}[test.field]
			base := map[string][]string{
				"FR-TEST-001":  {"Status: PROPOSED", "Priority: MUST", "Source: SRC-001", "Actor: User"},
				"NFR-TEST-001": {"Status: PROPOSED", "Priority: SHOULD", "Source: SRC-001", "Testability: TESTABLE"},
				"ENV-TEST-001": {"State: PLANNED", "Source: SRC-001"},
				"DEV-TEST-001": {"Status: TODO", "Priority: HIGH", "Requirements: FR-TEST-001", "Design: DES-TEST-001", "Environment: ENV-TEST-001", "Depends On: —"},
				"TC-TEST-001":  {"Requirements: FR-TEST-001", "Acceptance Criteria: AC-TEST-001", "Type: FUNCTIONAL", "Priority: HIGH", "Execution: MANUAL", "Status: NOT_TESTED"},
			}[test.entity]
			for index := range base {
				if strings.HasPrefix(base[index], test.field+":") {
					base[index] = test.field + ": " + value
				}
			}
			var fields strings.Builder
			for _, field := range base {
				fields.WriteString("- " + field + "\n")
			}
			data := []byte("---\nschema_version: 1\ndocument: " + test.kind + "\nstatus: DRAFT\nrevision: 1\n---\n# " + title + "\n\n## " + section + "\n\n### " + test.entity + " — Example\n" + fields.String())
			if _, err := Parse(test.kind, data); err == nil || !strings.Contains(err.Error(), "FIELD_ENUM_INVALID") {
				t.Fatalf("Parse() error=%v; want invalid enum diagnostic", err)
			}
		})
	}
}

func TestParseRejectsApprovedDocumentWithoutHashApproval(t *testing.T) {
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: APPROVED\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n\n## Scope\ny\n")
	if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "APPROVAL_MISSING") {
		t.Fatalf("Parse() error=%v; want approval missing", err)
	}
}

func TestParseRejectsEntityKindAndEnumErrors(t *testing.T) {
	wrongKind := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n## Scope\ny\n\n### DES-STOCK-001 — Wrong entity type\n- Status: PROPOSED\n")
	if _, err := Parse("PRD", wrongKind); err == nil || !strings.Contains(err.Error(), "ID_INVALID_KIND") {
		t.Fatalf("wrong entity kind error=%v", err)
	}
	wrongEnum := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n## Scope\ny\n\n## Functional Requirements\n\n### FR-STOCK-001 — Invalid status\n- Status: DONE\n- Priority: MUST\n- Source: SRC-001\n- Actor: User\n")
	if _, err := Parse("PRD", wrongEnum); err == nil || !strings.Contains(err.Error(), "FIELD_ENUM_INVALID") {
		t.Fatalf("wrong enum error=%v", err)
	}
}

func TestParseRejectsDuplicateAcceptanceCriteriaIDs(t *testing.T) {
	body := "# Product Requirements Document\n\n## Context\nx\n## Scope\ny\n\n## Functional Requirements\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: User\n\n#### Acceptance Criteria\n- AC-STOCK-001: first\n- AC-STOCK-001: second\n"
	data := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n" + body)
	if _, err := Parse("PRD", data); err == nil || !strings.Contains(err.Error(), "ID_DUPLICATE: AC-STOCK-001") {
		t.Fatalf("duplicate AC error=%v", err)
	}
}

func TestQCPlanApprovalSurvivesExecutionRecordUpdates(t *testing.T) {
	body := "# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Update stock\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: NOT_TESTED\n\n#### Expected Result\nStock increases by one.\n\n#### Actual Result\nNot executed.\n\n#### Execution Record\n- Executed By: —\n- Executed At: —\n- Environment: —\n- Build: —\n- Evidence: —\n"
	approved := func(value string) []byte {
		return []byte("---\nschema_version: 1\ndocument: QC\nstatus: APPROVED\nrevision: 2\napproval:\n  algorithm: sha256-v1\n  actor: tester\n  approved_at: 2026-12-22T00:00:00Z\n  scope: QC_PLAN\n  content_hash: " + ApprovalHashFor("QC", "QC_PLAN", []byte(value)) + "\n---\n" + value)
	}
	data := approved(body)
	if _, err := Parse("QC", data); err != nil {
		t.Fatalf("approved plan should parse: %v", err)
	}
	resultChanged := strings.Replace(body, "Status: NOT_TESTED", "Status: PASS", 1)
	resultChanged = strings.Replace(resultChanged, "Not executed.", "Stock increased by one.", 1)
	resultChanged = strings.Replace(resultChanged, "Executed By: —", "Executed By: tester", 1)
	resultChanged = strings.Replace(resultChanged, "Executed At: —", "Executed At: 2026-12-22T00:00:00Z", 1)
	resultChanged = strings.Replace(resultChanged, "Environment: —", "Environment: local", 1)
	resultChanged = strings.Replace(resultChanged, "Build: —", "Build: build-1", 1)
	resultChanged = strings.Replace(resultChanged, "Evidence: —", "Evidence: run-1", 1)
	if _, err := Parse("QC", approved(resultChanged)); err != nil {
		t.Fatalf("execution result invalidated plan approval: %v", err)
	}
	planChanged := strings.Replace(body, "Stock increases by one.", "Stock increases by two.", 1)
	stale := strings.Replace(string(approved(body)), body, planChanged, 1)
	if _, err := Parse("QC", []byte(stale)); err == nil || !strings.Contains(err.Error(), "APPROVAL_STALE") {
		t.Fatalf("plan change error=%v", err)
	}
}
