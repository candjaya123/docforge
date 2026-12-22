package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docforge/internal/document"
	"docforge/internal/platform"
	"docforge/internal/project"
	"docforge/internal/qc"
)

func TestInspectRequiresHumanReleaseApprovalAfterCurrentPassingQC(t *testing.T) {
	root := t.TempDir()
	initStatusProject(t, root)
	prd := approvedStatusPRD("stock works")
	if err := platform.Write(root, "PRD", "", []byte(prd)); err != nil {
		t.Fatal(err)
	}
	qc := passingStatusQC()
	if err := platform.Write(root, "QC", "", []byte(qc)); err != nil {
		t.Fatal(err)
	}

	got := Inspect(root)
	if got.Readiness != "READY_FOR_RELEASE_REVIEW" {
		t.Fatalf("readiness = %s, blockers=%v", got.Readiness, got.Blockers)
	}
	if !hasBlocker(got.Blockers, "human release approval is still required") {
		t.Fatalf("human approval blocker missing: %v", got.Blockers)
	}
}

func TestInspectBlocksChangedPRDAfterQCWasRecorded(t *testing.T) {
	root := t.TempDir()
	initStatusProject(t, root)
	prd := []byte(approvedStatusPRD("stock works"))
	if err := platform.Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "QC", "", []byte(passingStatusQC())); err != nil {
		t.Fatal(err)
	}
	changed := []byte(approvedStatusPRD("stock updates exactly once"))
	if err := platform.Write(root, "PRD", platform.Hash(prd), changed); err != nil {
		t.Fatal(err)
	}

	got := Inspect(root)
	if got.Readiness != "BLOCKED" || !hasBlocker(got.Blockers, "QC needs review") {
		t.Fatalf("stale QC did not block readiness: %#v", got)
	}
}

func TestInspectBlocksPASSResultsFromDifferentTargetBuild(t *testing.T) {
	root := t.TempDir()
	initStatusProject(t, root)
	if err := platform.Write(root, "PRD", "", []byte(approvedStatusPRD("stock works"))); err != nil {
		t.Fatal(err)
	}
	qc := strings.Replace(passingStatusQC(), "Build: build-1", "Build: build-old", 1)
	if err := platform.Write(root, "QC", "", []byte(qc)); err != nil {
		t.Fatal(err)
	}
	got := Inspect(root)
	if got.Readiness != "BLOCKED" || !hasBlocker(got.Blockers, "configured target environment and build") {
		t.Fatalf("old target build did not block readiness: %#v", got)
	}
}

func approvedStatusPRD(ac string) string {
	body := "# Product Requirements Document\n\n## Context\nStock control.\n\n## Scope\nOne stock update.\n\n## Functional Requirements\n\n### FR-STOCK-001 — Update stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: operator\n\n#### Description\nAn operator updates the stock item.\n\n#### Acceptance Criteria\n- AC-STOCK-001: " + ac + "\n"
	return "---\nschema_version: 1\ndocument: PRD\nstatus: APPROVED\nrevision: 1\napproval:\n  algorithm: sha256-v1\n  actor: tester\n  approved_at: 2026-12-22T00:00:00Z\n  scope: project\n  content_hash: " + document.ApprovalHash([]byte(body)) + "\n---\n" + body
}

func passingStatusQC() string {
	prd := approvedStatusPRD("stock works")
	fingerprint, err := qc.CaseSourceFingerprint([]byte(prd), []string{"FR-STOCK-001"}, []string{"AC-STOCK-001"})
	if err != nil {
		panic(err)
	}
	return "---\nschema_version: 1\ndocument: QC\nstatus: DRAFT\nrevision: 1\n---\n# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Stock update\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: PASS\n\n#### Preconditions\nA stock item and operator account are available.\n\n#### Test Data\nOne valid stock adjustment.\n\n#### Test Steps\nSubmit one stock adjustment and read the resulting balance.\n\n#### Expected Result\nStock increases once.\n\n#### Actual Result\nStock updated once.\n\n#### Execution Record\n- Executed By: tester\n- Executed At: 2026-12-22T00:00:00Z\n- Environment: local\n- Build: build-1\n- Evidence: test-run-1\n- PRD Fingerprint: " + fingerprint + "\n"
}

func hasBlocker(blockers []string, contains string) bool {
	for _, blocker := range blockers {
		if strings.Contains(blocker, contains) {
			return true
		}
	}
	return false
}

func initStatusProject(t *testing.T, root string) {
	t.Helper()
	if _, err := project.Init(root, "Status sample"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".docforge", "project.yaml")
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(config), "qc_target: staging", "qc_target: local", 1)
	updated = strings.Replace(updated, "qc_target_build: \"\"", "qc_target_build: build-1", 1)
	updated = strings.Replace(updated, "sources: []", "sources:\n  - id: SRC-001\n    path: ../brief.md\n    kind: requirement\n    classification: internal", 1)
	if err := os.WriteFile(path, []byte(updated), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "brief.md"), []byte("Stock tracking brief."), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestQCRecordPreservesApprovalOfPlanScope(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "PRD", "", []byte(approvedStatusPRD("stock works"))); err != nil {
		t.Fatal(err)
	}
	qcPlan := "---\nschema_version: 1\ndocument: QC\nstatus: DRAFT\nrevision: 1\n---\n# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Stock update\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: NOT_TESTED\n\n#### Expected Result\nStock updates once.\n\n#### Actual Result\nNot executed.\n\n#### Execution Record\n- Executed By: —\n- Executed At: —\n- Environment: —\n- Build: —\n- Evidence: —\n"
	if err := platform.Write(root, "QC", "", []byte(qcPlan)); err != nil {
		t.Fatal(err)
	}
	current, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	if err := Approve(root, "QC", "QC_PLAN", "tester", platform.Hash(current)); err != nil {
		t.Fatal(err)
	}
	approved, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	input, _ := json.Marshal(qc.RecordInput{Status: "PASS", ActualResult: "Stock updated once.", ExecutedBy: "tester", ExecutedAt: "2026-12-22T00:00:00Z", Environment: "local", Build: "build-1", Evidence: "run-1"})
	if err := qc.Record(root, "TC-STOCK-001", platform.Hash(approved), input); err != nil {
		t.Fatal(err)
	}
	updated, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := document.Parse("QC", updated)
	if err != nil || parsed.Status != "APPROVED" {
		t.Fatalf("record invalidated QC plan approval: status=%q err=%v", parsed.Status, err)
	}
}
