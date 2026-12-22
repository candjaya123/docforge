package validation

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTraceabilityMapsConfirmedRequirementsToCases(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := `---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
test
## Scope
test
## Functional Requirements
### FR-STOCK-001 — Update stock
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001
- Actor: operator
#### Acceptance Criteria
- AC-STOCK-001: stock changes once
`
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Update stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED
`
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), []byte(prd), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "QC.md"), []byte(qc), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Traceability(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Requirements) != 1 || len(got.Requirements[0].AcceptanceCriteria) != 1 || len(got.Requirements[0].AcceptanceCriteria[0].Cases) != 1 {
		t.Fatalf("traceability=%#v", got)
	}
	if got.Requirements[0].AcceptanceCriteria[0].Cases[0].ID != "TC-STOCK-001" {
		t.Fatalf("case not mapped: %#v", got.Requirements[0])
	}
}
