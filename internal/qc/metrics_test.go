package qc

import (
	"strings"
	"testing"
)

func TestCoverageUsesApprovedRequirementsAndZeroIsNA(t *testing.T) {
	prd := approvedPRD(`# Product Requirements Document

## Context
x
## Scope
y
## Example text
` + "```markdown\n" + `
### FR-FAKE-001 — Example only
- Status: CONFIRMED
#### Acceptance Criteria
- AC-FAKE-001: not a live requirement
` + "```\n" + `
## Functional Requirements
### FR-STOCK-001 — Change stock
- Status: CONFIRMED
- Priority: MUST
#### Acceptance Criteria
- AC-STOCK-001: works
### FR-STOCK-002 — retired
- Status: RETIRED
- Priority: MUST
#### Acceptance Criteria
- AC-STOCK-002: old
`)
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
` + "```markdown\n" + `
### TC-FAKE-001 — Example only
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Status: PASS
` + "```\n" + `
### TC-STOCK-001 — Check stock
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED
`
	got, err := Coverage(prd, qc)
	if err != nil {
		t.Fatal(err)
	}
	if got.RequirementsTotal != 1 || got.RequirementsCovered != 1 || got.AcceptanceCriteriaCovered != 1 || got.PassRate != "N/A" || got.ExecutedCoverage != "0/1" {
		t.Fatalf("metrics = %#v", got)
	}
}

func TestCoverageRejectsAcceptanceCriteriaLinkedToWrongRequirement(t *testing.T) {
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
- AC-STOCK-001: updates stock
### FR-USER-001 — User
- Status: CONFIRMED
- Priority: MUST
#### Acceptance Criteria
- AC-USER-001: authenticates
`)
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-USER-001 — User test
- Requirements: FR-USER-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED
`
	if _, err := Coverage(prd, qc); err == nil {
		t.Fatal("expected mismatched requirement/AC mapping to be rejected")
	}
}

func TestCoverageDoesNotCountPassWithoutExecutionEvidence(t *testing.T) {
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
- AC-STOCK-001: updates stock
`)
	qc := `---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases
### TC-STOCK-001 — Stock test
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: PASS

#### Actual Result
Worked.

#### Execution Record
- Executed By: tester
- Executed At: 2026-12-22T00:00:00Z
- Environment: local
- Build: abc
- Evidence: —
`
	got, err := Coverage(prd, qc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pass != 0 || got.InvalidResults != 1 || got.ExecutedCoverage != "0/1" {
		t.Fatalf("evidence-free PASS counted: %#v", got)
	}
}

func TestCoverageStalesOnlyCasesLinkedToChangedAcceptanceCriteria(t *testing.T) {
	prdBody := func(first, second string) string {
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
- AC-STOCK-002: ` + second + `
`
	}
	prdBefore := approvedPRD(prdBody("Stock changes by the requested amount.", "The history shows the saved entry."))
	prdAfter := approvedPRD(prdBody("Stock changes by the requested amount and names the operator.", "The history shows the saved entry."))
	qc := `---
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
- Status: PASS

#### Actual Result
Stock was adjusted correctly.

#### Execution Record
- Executed By: tester
- Executed At: 2026-12-22T00:00:00Z
- Environment: staging
- Build: build-1
- Evidence: run-stock-1
- PRD Fingerprint: ` + mustCaseSourceFingerprint(t, []byte(prdBefore), []string{"FR-STOCK-001"}, []string{"AC-STOCK-001"}) + `

### TC-STOCK-002 — View history
- Requirements: FR-STOCK-002
- Acceptance Criteria: AC-STOCK-002
- Type: FUNCTIONAL
- Priority: HIGH
- Execution: MANUAL
- Status: PASS

#### Actual Result
The history showed the saved entry.

#### Execution Record
- Executed By: tester
- Executed At: 2026-12-22T00:00:00Z
- Environment: staging
- Build: build-1
- Evidence: run-stock-2
- PRD Fingerprint: ` + mustCaseSourceFingerprint(t, []byte(prdBefore), []string{"FR-STOCK-002"}, []string{"AC-STOCK-002"}) + `
`
	before, err := Coverage(prdBefore, qc)
	if err != nil || before.Pass != 2 || before.Stale != 0 {
		t.Fatalf("before metrics=%#v err=%v", before, err)
	}
	after, err := Coverage(prdAfter, qc)
	if err != nil {
		t.Fatal(err)
	}
	if after.Pass != 1 || after.Stale != 1 || len(after.StaleCases) != 1 || after.StaleCases[0] != "TC-STOCK-001" {
		t.Fatalf("one AC change should stale only its linked case: %#v", after)
	}
}

func TestCoverageRejectsManualPassWithNonUTCOrCredentialEvidence(t *testing.T) {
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
	fingerprint := mustCaseSourceFingerprint(t, []byte(prd), []string{"FR-STOCK-001"}, []string{"AC-STOCK-001"})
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
- Status: PASS

#### Actual Result
Stock updated once.

#### Execution Record
- Executed By: tester
- Executed At: 2026-12-22T00:00:00Z
- Environment: staging
- Build: build-1
- Evidence: run-1
- PRD Fingerprint: ` + fingerprint + `
`
	for name, invalid := range map[string]string{
		"non-UTC timestamp":      strings.Replace(qc, "2026-12-22T00:00:00Z", "2026-12-22T08:00:00+08:00", 1),
		"credential in evidence": strings.Replace(qc, "run-1", "api_key=super-secret-token-value", 1),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Coverage(prd, invalid)
			if err != nil {
				t.Fatal(err)
			}
			if got.Pass != 0 || got.InvalidResults != 1 {
				t.Fatalf("unsafe manual PASS counted: %#v", got)
			}
		})
	}
}

func mustCaseSourceFingerprint(t *testing.T, prd []byte, reqs, acs []string) string {
	t.Helper()
	fingerprint, err := caseSourceFingerprint(prd, reqs, acs)
	if err != nil {
		t.Fatal(err)
	}
	return fingerprint
}
