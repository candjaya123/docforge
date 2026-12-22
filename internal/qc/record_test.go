package qc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docforge/internal/platform"
)

func TestRecordRejectsPassWithoutEvidence(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := approvedPRD(`# Product Requirements Document

## Context
x
## Scope
y
`)
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —
`
	_ = os.WriteFile(filepath.Join(dir, "PRD.md"), []byte(prd), 0o600)
	if err := platform.Write(root, "QC", "", []byte(qc)); err != nil {
		t.Fatal(err)
	}
	input, _ := json.Marshal(RecordInput{Status: "PASS", ActualResult: "worked", ExecutedBy: "qa", ExecutedAt: "2026-12-22T00:00:00Z", Environment: "local", Build: "abc"})
	if err := Record(root, "TC-STOCK-001", platform.Hash([]byte(qc)), input); err == nil || !strings.Contains(err.Error(), "evidence") {
		t.Fatalf("Record() error = %v", err)
	}
}

func TestRecordRequiresPresentAndApprovedPRD(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	qc := []byte(`---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —
`)
	if err := os.WriteFile(filepath.Join(dir, "QC.md"), qc, 0o600); err != nil {
		t.Fatal(err)
	}
	input, _ := json.Marshal(RecordInput{Status: "BLOCKED", ActualResult: "fixture unavailable", ExecutedBy: "tester", ExecutedAt: "2026-12-22T00:00:00Z"})
	if err := Record(root, "TC-STOCK-001", platform.Hash(qc), input); err == nil {
		t.Fatal("record accepted without a saved PRD")
	}
	draft := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nStock.\n\n## Scope\nOne stock adjustment.\n")
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), draft, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Record(root, "TC-STOCK-001", platform.Hash(qc), input); err == nil || !strings.Contains(err.Error(), "PRD_NOT_APPROVED") {
		t.Fatalf("record with draft PRD error=%v; want PRD_NOT_APPROVED", err)
	}
}

func TestRecordStoresBlockedAndSkippedAttempts(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := approvedPRD(`# Product Requirements Document

## Context
Two stock checks.
## Scope
One stock item.
## Functional Requirements
### FR-STOCK-001 — Adjust stock
- Status: CONFIRMED
- Priority: MUST
#### Acceptance Criteria
- AC-STOCK-001: Nonzero amount is stored.
- AC-STOCK-002: Zero amount is rejected.
`)
	qc := []byte(`---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Nonzero adjustment
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Expected Result
Nonzero amount is stored.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-002 — Zero adjustment
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-002
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Expected Result
Zero amount is rejected.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —
`)
	if err := os.WriteFile(filepath.Join(dir, "PRD.md"), []byte(prd), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "QC", "", qc); err != nil {
		t.Fatal(err)
	}
	current, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	blocked, _ := json.Marshal(RecordInput{Status: "BLOCKED", ActualResult: "authorized fixture unavailable", ExecutedBy: "tester", ExecutedAt: "2026-12-22T00:00:00Z"})
	if err := Record(root, "TC-STOCK-001", platform.Hash(current), blocked); err != nil {
		t.Fatal(err)
	}
	current, err = platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	skipped, _ := json.Marshal(RecordInput{Status: "SKIPPED", ActualResult: "dependency unavailable", ExecutedBy: "tester", ExecutedAt: "2026-12-22T01:00:00Z"})
	if err := Record(root, "TC-STOCK-002", platform.Hash(current), skipped); err != nil {
		t.Fatal(err)
	}
	current, err = platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	metrics, err := Coverage(prd, string(current))
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Blocked != 1 || metrics.Skipped != 1 || metrics.Pass != 0 || metrics.CasesExecuted != 2 {
		t.Fatalf("blocked/skipped metrics=%#v", metrics)
	}
}

func TestRecordWritesPreviousPassWhenRetested(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := approvedPRD(`# Product Requirements Document

## Context
x
## Scope
y
## Functional Requirements
### FR-STOCK-001 — Stock
- Status: CONFIRMED
- Priority: MUST
#### Acceptance Criteria
- AC-STOCK-001: stock updates once
`)
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Expected Result
It works.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —
`
	_ = os.WriteFile(filepath.Join(dir, "PRD.md"), []byte(prd), 0o600)
	if err := platform.Write(root, "QC", "", []byte(qc)); err != nil {
		t.Fatal(err)
	}
	current, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	first, _ := json.Marshal(RecordInput{Status: "PASS", ActualResult: "observed good", ExecutedBy: "qa", ExecutedAt: "2026-12-22T00:00:00Z", Environment: "local", Build: "abc", Evidence: "run-1"})
	if err := Record(root, "TC-STOCK-001", platform.Hash(current), first); err != nil {
		t.Fatal(err)
	}
	current, err = os.ReadFile(filepath.Join(dir, "QC.md"))
	if err != nil {
		t.Fatal(err)
	}
	second, _ := json.Marshal(RecordInput{Status: "FAIL", ActualResult: "regressed", ExecutedBy: "qa", ExecutedAt: "2026-12-22T01:00:00Z", Environment: "local", Build: "def", Evidence: "run-2"})
	if err := Record(root, "TC-STOCK-001", platform.Hash(current), second); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "QC.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "#### Previous Result\n- Status: PASS") || !strings.Contains(string(got), "#### Actual Result\nregressed") {
		t.Fatalf("result/history not stored correctly:\n%s", got)
	}
}

func TestRecordRejectsTrailingJSONAndCredentialEvidence(t *testing.T) {
	base := RecordInput{Status: "PASS", ActualResult: "observed", ExecutedBy: "tester", ExecutedAt: "2026-12-22T00:00:00Z", Environment: "local", Build: "build-1", Evidence: "run-1"}
	raw, _ := json.Marshal(base)
	if err := Record(t.TempDir(), "TC-STOCK-001", "", append(raw, []byte(" {}")...)); err == nil || !strings.Contains(err.Error(), "multiple JSON") {
		t.Fatalf("trailing JSON error=%v", err)
	}
	base.Evidence = "https://example.invalid/result?token=super-secret-token-value"
	raw, _ = json.Marshal(base)
	if err := Record(t.TempDir(), "TC-STOCK-001", "", raw); err == nil || !strings.Contains(err.Error(), "credential-like") {
		t.Fatalf("credential evidence error=%v", err)
	}
}

func TestRecordRequiresUTCExecutionTime(t *testing.T) {
	in := RecordInput{Status: "PASS", ActualResult: "observed", ExecutedBy: "tester", ExecutedAt: "2026-12-22T08:00:00+08:00", Environment: "local", Build: "build-1", Evidence: "run-1"}
	raw, _ := json.Marshal(in)
	if err := Record(t.TempDir(), "TC-STOCK-001", "", raw); err == nil || !strings.Contains(err.Error(), "RFC3339") {
		t.Fatalf("non-UTC time error=%v", err)
	}
}
