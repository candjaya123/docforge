package cli

import (
	"bytes"
	"docforge/internal/platform"
	"docforge/internal/project"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersionAndHelp(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"version", []string{"version"}, "docforge dev"},
		{"help", []string{"--help"}, "Usage:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := Run(tc.args, &out, &errOut)
			if code != 0 || !strings.Contains(out.String(), tc.want) || errOut.Len() != 0 {
				t.Fatalf("Run() = %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestInitCreatesNamedProjectUnderParent(t *testing.T) {
	parent := t.TempDir()
	t.Setenv("APPDATA", t.TempDir())
	var out, errOut bytes.Buffer
	if code := Run([]string{"init", "--parent", parent, "--name", "Pantry"}, &out, &errOut); code != 0 {
		t.Fatalf("Run() = %d, stderr %q", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(parent, "Pantry", ".docforge", "project.yaml")); err != nil {
		t.Fatalf("project metadata not created: %v", err)
	}
}

func TestRegisterExistingRepoPreservesSourceBytes(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", t.TempDir())
	sourcePath := filepath.Join(root, "main.go")
	source := []byte("package main\nfunc main() {}\n")
	if err := os.WriteFile(sourcePath, source, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := project.Init(root, "Existing repository"); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"register", "--project", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("register code=%d stderr=%q", code, stderr.String())
	}
	got, err := os.ReadFile(sourcePath)
	if err != nil || !bytes.Equal(got, source) {
		t.Fatalf("source bytes changed: got %q err=%v", got, err)
	}
}

func TestDoctorJSONEnvelope(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"doctor", "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("Run() = %d, stderr %q", code, errOut.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(out.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope["schema_version"] != float64(1) || envelope["data"] == nil || envelope["diagnostics"] == nil {
		t.Fatalf("unexpected envelope: %#v", envelope)
	}
}

func TestQCRecordRequiresExpectedHashAndStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := Run([]string{"qc", "record", "--project", "C:/project", "--case", "TC-STOCK-001"}, &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "--expect-hash HASH --stdin") {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
}

func TestDocsWriteUsageExplainsHashCheckedStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := RunIO([]string{"docs", "write"}, strings.NewReader(""), &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "docs write KIND --project PATH --expect-hash HASH") || !strings.Contains(errOut.String(), "candidate from stdin") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestDocsWriteHelpReturnsUsageSuccessfully(t *testing.T) {
	var out, errOut bytes.Buffer
	code := RunIO([]string{"docs", "write", "--help"}, strings.NewReader(""), &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "docs write KIND --project PATH --expect-hash HASH") || errOut.Len() != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestDocsWriteValidationErrorDoesNotEchoCandidate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", t.TempDir())
	if _, err := project.Init(root, "No secret output sample"); err != nil {
		t.Fatal(err)
	}
	secret := "SENTINEL-DO-NOT-PRINT-9472"
	candidate := "---\ndocument: PRD\nstatus: DRAFT\n---\n# " + secret + "\n"
	var stdout, stderr bytes.Buffer
	code := RunIO([]string{"docs", "write", "PRD", "--project", root, "--expect-hash", ""}, strings.NewReader(candidate), &stdout, &stderr)
	if code != 1 || stdout.Len() != 0 || strings.Contains(stderr.String(), secret) {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestDocsDiffDoesNotWriteProjectBytes(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Diff sample"); err != nil {
		t.Fatal(err)
	}
	current := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nCurrent.\n\n## Scope\nA stock update.\n")
	if err := platform.Write(root, "PRD", "", current); err != nil {
		t.Fatal(err)
	}
	candidate := strings.Replace(string(current), "Current.", "Proposed change.", 1)
	var stdout, stderr bytes.Buffer
	code := RunIO([]string{"docs", "diff", "PRD", "--project", root, "--stdin"}, strings.NewReader(candidate), &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("diff code=%d stderr=%s", code, stderr.String())
	}
	written, err := platform.Read(root, "PRD")
	if err != nil || string(written) != string(current) {
		t.Fatalf("diff changed project document: err=%v", err)
	}
	entries, err := os.ReadDir(filepath.Join(root, ".docforge"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("diff left unexpected files: %v", entries)
	}
}

func TestDocsDiffReportsAbsentDocumentWithoutWriting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", t.TempDir())
	if _, err := project.Init(root, "New QC sample"); err != nil {
		t.Fatal(err)
	}
	candidate, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge", "QC.md"))
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := RunIO([]string{"docs", "diff", "QC", "--project", root, "--stdin"}, bytes.NewReader(candidate), &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("diff code=%d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "CURRENT ABSENT") || !strings.Contains(stdout.String(), "CANDIDATE "+platform.Hash(candidate)) {
		t.Fatalf("diff output does not describe a new document: %s", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(root, ".docforge", "QC.md")); !os.IsNotExist(err) {
		t.Fatalf("diff wrote QC.md or returned an unexpected stat error: %v", err)
	}
}

func TestServeRejectsNonLoopbackBind(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run([]string{"serve", "--bind", "0.0.0.0", "--port", "8765"}, &stdout, &stderr)
	if code != 4 || !strings.Contains(stderr.String(), "server bind must be loopback") || stdout.Len() != 0 {
		t.Fatalf("serve non-loopback code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
}

func TestCLIEndToEndQCThenChangedPRDBlocksReadiness(t *testing.T) {
	parent := t.TempDir()
	t.Setenv("APPDATA", t.TempDir())
	root := filepath.Join(parent, "Pantry")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"init", "--parent", parent, "--name", "Pantry"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init code=%d stderr=%s", code, stderr.String())
	}
	configPath := filepath.Join(root, ".docforge", "project.yaml")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	config = []byte(strings.Replace(string(config), "qc_target_build: \"\"", "qc_target_build: build-1", 1))
	config = []byte(strings.Replace(string(config), "sources: []", "sources:\n  - id: SRC-001\n    path: ../brief.md\n    kind: requirement\n    classification: internal", 1))
	if err := os.WriteFile(configPath, config, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "brief.md"), []byte("Stock tracking brief."), 0o600); err != nil {
		t.Fatal(err)
	}
	prdBody := "# Product Requirements Document\n\n## Context\nStock tracking.\n\n## Scope\nOne stock update.\n\n## Functional Requirements\n\n### FR-STOCK-001 — Update stock\n- Status: CONFIRMED\n- Priority: MUST\n- Source: SRC-001\n- Actor: operator\n\n#### Description\nStock is updated once for each valid adjustment.\n\n#### Acceptance Criteria\n- AC-STOCK-001: stock increases once\n"
	prd := "---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n" + prdBody
	if code := RunIO([]string{"docs", "write", "PRD", "--project", root, "--expect-hash", ""}, strings.NewReader(prd), &stdout, &stderr); code != 0 {
		t.Fatalf("write PRD code=%d stderr=%s", code, stderr.String())
	}
	prdHash, err := platform.Read(root, "PRD")
	if err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"docs", "approve", "PRD", "--project", root, "--scope", "project", "--expect-hash", platform.Hash(prdHash)}, &stdout, &stderr); code != 0 {
		t.Fatalf("approve PRD code=%d stderr=%s", code, stderr.String())
	}
	qcPlan := "---\nschema_version: 1\ndocument: QC\nstatus: DRAFT\nrevision: 1\n---\n# Quality Control Plan\n\n## Test Cases\n\n### TC-STOCK-001 — Stock update\n- Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-001\n- Type: FUNCTIONAL\n- Priority: HIGH\n- Execution: MANUAL\n- Status: NOT_TESTED\n\n#### Preconditions\nA stock item and operator account are available.\n\n#### Test Data\nOne valid stock adjustment.\n\n#### Test Steps\nSubmit one stock adjustment and read the resulting balance.\n\n#### Expected Result\nStock increases once.\n\n#### Actual Result\nNot executed.\n\n#### Execution Record\n- Executed By: —\n- Executed At: —\n- Environment: —\n- Build: —\n- Evidence: —\n"
	if code := RunIO([]string{"docs", "write", "QC", "--project", root, "--expect-hash", ""}, strings.NewReader(qcPlan), &stdout, &stderr); code != 0 {
		t.Fatalf("write QC code=%d stderr=%s", code, stderr.String())
	}
	qcBytes, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"docs", "approve", "QC", "--project", root, "--scope", "QC_PLAN", "--expect-hash", platform.Hash(qcBytes)}, &stdout, &stderr); code != 0 {
		t.Fatalf("approve QC code=%d stderr=%s", code, stderr.String())
	}
	qcBytes, err = platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	record, _ := json.Marshal(map[string]string{"status": "PASS", "actual_result": "Stock increased once.", "executed_by": "tester", "executed_at": "2026-12-22T00:00:00Z", "environment": "staging", "build": "build-1", "evidence": "run-1"})
	if code := RunIO([]string{"qc", "record", "--project", root, "--case", "TC-STOCK-001", "--expect-hash", platform.Hash(qcBytes), "--stdin"}, strings.NewReader(string(record)), &stdout, &stderr); code != 0 {
		t.Fatalf("record QC code=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	var status map[string]any
	if code := Run([]string{"status", "--project", root, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("status code=%d stderr=%s", code, stderr.String())
	}
	if err := json.Unmarshal(stdout.Bytes(), &status); err != nil {
		t.Fatalf("status JSON: %v, output=%s", err, stdout.String())
	}
	data := status["data"].(map[string]any)
	if data["readiness"] != "READY_FOR_RELEASE_REVIEW" {
		t.Fatalf("readiness before change=%v blockers=%v", data["readiness"], data["blockers"])
	}

	changedBody := strings.Replace(prdBody, "stock increases once", "stock increases exactly once", 1)
	changedPRD := "---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 2\n---\n" + changedBody
	currentPRD, err := platform.Read(root, "PRD")
	if err != nil {
		t.Fatal(err)
	}
	if code := RunIO([]string{"docs", "write", "PRD", "--project", root, "--expect-hash", platform.Hash(currentPRD)}, strings.NewReader(changedPRD), &stdout, &stderr); code != 0 {
		t.Fatalf("change PRD code=%d stderr=%s", code, stderr.String())
	}
	currentPRD, err = platform.Read(root, "PRD")
	if err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"docs", "approve", "PRD", "--project", root, "--scope", "project", "--expect-hash", platform.Hash(currentPRD)}, &stdout, &stderr); code != 0 {
		t.Fatalf("reapprove PRD code=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	if code := Run([]string{"status", "--project", root, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("changed status code=%d stderr=%s", code, stderr.String())
	}
	if err := json.Unmarshal(stdout.Bytes(), &status); err != nil {
		t.Fatalf("changed status JSON: %v", err)
	}
	data = status["data"].(map[string]any)
	if data["readiness"] != "BLOCKED" || !strings.Contains(strings.Join(anyStrings(data["blockers"]), " "), "QC needs review") {
		t.Fatalf("changed PRD did not block readiness: %#v", data)
	}
	currentQC, err := platform.Read(root, "QC")
	if err != nil {
		t.Fatal(err)
	}
	if code := RunIO([]string{"docs", "sync", "QC", "--project", root, "--expect-hash", platform.Hash(currentQC), "--stdin"}, strings.NewReader(string(currentQC)), &stdout, &stderr); code != 0 {
		t.Fatalf("sync QC code=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	if code := Run([]string{"qc", "coverage", "--project", root, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("coverage after sync code=%d stderr=%s", code, stderr.String())
	}
	var coverage map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &coverage); err != nil {
		t.Fatalf("coverage JSON: %v", err)
	}
	metrics := coverage["data"].(map[string]any)
	if metrics["stale"] != float64(1) || metrics["pass"] != float64(0) {
		t.Fatalf("synced changed case should be stale, not current PASS: %#v", metrics)
	}
}

func anyStrings(value any) []string {
	items, _ := value.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

func TestUnknownCommandIsInvalidInput(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"made-up"}, &out, &errOut); code != 2 || errOut.Len() == 0 {
		t.Fatalf("Run() = %d, stderr %q", code, errOut.String())
	}
}

func TestDocsWriteRejectsStaleHash(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Pantry"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".docforge", "PRD.md")
	current := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := os.WriteFile(path, current, 0o600); err != nil {
		t.Fatal(err)
	}
	candidate := strings.NewReader("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 2\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nC\n")
	var out, errOut bytes.Buffer
	code := RunIO([]string{"docs", "write", "PRD", "--project", root, "--expect-hash", "stale"}, candidate, &out, &errOut)
	if code != 3 {
		t.Fatalf("RunIO() = %d, stderr %q; want conflict 3", code, errOut.String())
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != string(current) {
		t.Fatalf("stale write changed current file: %v", err)
	}
}

func TestDocsWriteRejectsManualEditAfterDiffAndPreservesManualBytes(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Manual edit race"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".docforge", "PRD.md")
	current := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nBefore preview.\n\n## Scope\nA small local tool.\n")
	if err := platform.Write(root, "PRD", "", current); err != nil {
		t.Fatal(err)
	}
	candidate := []byte(strings.Replace(string(current), "Before preview.", "Candidate change.", 1))
	var diffOut, diffErr bytes.Buffer
	if code := RunIO([]string{"docs", "diff", "PRD", "--project", root, "--stdin"}, bytes.NewReader(candidate), &diffOut, &diffErr); code != 0 || diffErr.Len() != 0 {
		t.Fatalf("diff code=%d stderr=%q", code, diffErr.String())
	}
	manual := []byte(strings.Replace(string(current), "Before preview.", "Manual change.", 1))
	if err := os.WriteFile(path, manual, 0o600); err != nil {
		t.Fatal(err)
	}
	var writeOut, writeErr bytes.Buffer
	code := RunIO([]string{"docs", "write", "PRD", "--project", root, "--expect-hash", platform.Hash(current)}, bytes.NewReader(candidate), &writeOut, &writeErr)
	if code != 3 || !strings.Contains(writeErr.String(), "stale hash") {
		t.Fatalf("write code=%d stderr=%q; want stale conflict 3", code, writeErr.String())
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, manual) {
		t.Fatalf("manual bytes changed after stale candidate: got %q err=%v", got, err)
	}
}

func TestDocsGetJSONIncludesCurrentHashAndContent(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Pantry"); err != nil {
		t.Fatal(err)
	}
	body := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA\n\n## Scope\nB\n")
	if err := os.WriteFile(filepath.Join(root, ".docforge", "PRD.md"), body, 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"docs", "get", "PRD", "--project", root, "--json"}, &out, &errOut); code != 0 {
		t.Fatalf("get code=%d stderr=%q", code, errOut.String())
	}
	var result struct {
		SchemaVersion int `json:"schema_version"`
		Data          struct {
			Hash    string `json:"hash"`
			Content string `json:"content"`
			Status  string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.SchemaVersion != 1 || result.Data.Hash != platform.Hash(body) || result.Data.Content != string(body) || result.Data.Status != "DRAFT" {
		t.Fatalf("get response=%#v", result)
	}
}
