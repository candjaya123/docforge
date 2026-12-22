package qc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docforge/internal/platform"
)

func TestSyncInvalidatesOnlyChangedCaseAndPreservesItsPriorResult(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	prdBody := func(first string) string {
		return `# Product Requirements Document

## Context
Two stock behaviors.
## Scope
Check both behaviors.
## Functional Requirements
### FR-STOCK-001 — Adjust stock
- Status: CONFIRMED
- Priority: MUST
#### Acceptance Criteria
- AC-STOCK-001: ` + first + `
### FR-STOCK-002 — View history
- Status: CONFIRMED
- Priority: SHOULD
#### Acceptance Criteria
- AC-STOCK-002: The history shows the saved entry.
`
	}
	prdBefore := []byte(approvedPRD(prdBody("Stock changes by the requested amount.")))
	if err := platform.Write(root, "PRD", "", prdBefore); err != nil {
		t.Fatal(err)
	}
	qcPlan := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Adjust stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Expected Result
Stock changes by the requested amount.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-002 — View history
- Requirements: FR-STOCK-002
- Acceptance Criteria: AC-STOCK-002
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Expected Result
The history shows the saved entry.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —
`
	if err := platform.Write(root, "QC", "", []byte(qcPlan)); err != nil {
		t.Fatal(err)
	}
	for index, caseID := range []string{"TC-STOCK-001", "TC-STOCK-002"} {
		current, err := platform.Read(root, "QC")
		if err != nil {
			t.Fatal(err)
		}
		input, _ := json.Marshal(RecordInput{Status: "PASS", ActualResult: "The observed result matched.", ExecutedBy: "tester", ExecutedAt: "2026-12-22T00:00:00Z", Environment: "staging", Build: "build-1", Evidence: []string{"run-stock-1", "run-stock-2"}[index]})
		if err := Record(root, caseID, platform.Hash(current), input); err != nil {
			t.Fatal(err)
		}
	}

	currentPRD, err := platform.Read(root, "PRD")
	if err != nil {
		t.Fatal(err)
	}
	prdAfter := []byte(approvedPRD(prdBody("Stock changes by the requested amount and names the operator.")))
	if err := platform.Write(root, "PRD", platform.Hash(currentPRD), prdAfter); err != nil {
		t.Fatal(err)
	}
	currentQC, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	candidate := []byte(strings.Replace(string(currentQC), "Stock changes by the requested amount.", "Stock also names the operator.", 1))
	if err := Sync(root, platform.Hash(currentQC), candidate); err != nil {
		t.Fatal(err)
	}
	syncedQC, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	metrics, err := Coverage(string(prdAfter), string(syncedQC))
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Pass != 1 || metrics.Stale != 1 || len(metrics.StaleCases) != 1 || metrics.StaleCases[0] != "TC-STOCK-001" {
		t.Fatalf("sync did not selectively invalidate result: %#v", metrics)
	}
	if strings.Contains(string(syncedQC), "### TC-STOCK-001 — Adjust stock\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Status: PASS") {
		t.Fatal("changed case still declares PASS")
	}
	caseOne := blocks(string(syncedQC))[0][1]
	if !strings.Contains(caseOne, "- Status: NEEDS_REVIEW") || !strings.Contains(caseOne, "#### Previous Result\n- Status: PASS") || !strings.Contains(caseOne, "- Evidence: run-stock-1") || !strings.Contains(caseOne, "- Expected Result: Stock changes by the requested amount.") || !strings.Contains(caseOne, "- Stale Reason: case TC-STOCK-001") || !strings.Contains(caseOne, "- PRD Fingerprint: ") {
		t.Fatalf("stale case did not retain its previous evidence:\n%s", caseOne)
	}
	caseTwo := blocks(string(syncedQC))[1][1]
	if !strings.Contains(caseTwo, "- Status: PASS") || !strings.Contains(caseTwo, "- Evidence: run-stock-2") {
		t.Fatalf("unrelated case was changed:\n%s", caseTwo)
	}
}
