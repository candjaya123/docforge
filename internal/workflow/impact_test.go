package workflow

import (
	"docforge/internal/platform"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImpactMarksDerivedDocStaleAfterPRDHashChanges(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	prd := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\na\n\n## Scope\nb\n")
	tdd := []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\na\n\n## Design Decisions\nb\n")
	if err := platform.Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "TDD", "", tdd); err != nil {
		t.Fatal(err)
	}
	first := Impact(root)
	if len(first) != 1 || first[0].Status != "CURRENT" {
		t.Fatalf("impact=%#v", first)
	}
	changed := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 2\n---\n# Product Requirements Document\n\n## Context\nchanged\n\n## Scope\nb\n")
	if err := platform.Write(root, "PRD", platform.Hash(prd), changed); err != nil {
		t.Fatal(err)
	}
	after := Impact(root)
	if len(after) != 1 || after[0].Status != "NEEDS_REVIEW" {
		t.Fatalf("impact=%#v", after)
	}
	tddPath := filepath.Join(dir, "TDD.md")
	currentTDD, err := os.ReadFile(tddPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "TDD", platform.Hash(currentTDD), currentTDD); err != nil {
		t.Fatal(err)
	}
	stillStale := Impact(root)
	if stillStale[0].Status != "NEEDS_REVIEW" {
		t.Fatalf("ordinary write cleared impact: %#v", stillStale)
	}
	updatedTDD, err := os.ReadFile(tddPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteRefreshingDependencies(root, "TDD", platform.Hash(updatedTDD), updatedTDD); err != nil {
		t.Fatal(err)
	}
	refreshed := Impact(root)
	if refreshed[0].Status != "CURRENT" {
		t.Fatalf("explicit refresh did not clear impact: %#v", refreshed)
	}
}

func TestImpactReportsOnlyDerivedEntitiesLinkedToChangedRequirement(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".docforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge")
	read := func(kind string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, kind+".md"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	prd := read("PRD")
	tdd := strings.Replace(string(read("TDD")), "## Components and Interfaces", "### DES-STOCK-002 — Review adjustment history\n- Status: PROPOSED\n- Requirements: FR-STOCK-002\n\n#### Decision\nUse a separate read view.\n\n## Components and Interfaces", 1)
	infra := read("INFRA")
	tasks := strings.Replace(string(read("TASKS")), "- Design: DES-STOCK-001\n- Environment: ENV-STOCK-001\n- Depends On: DEV-STOCK-001", "- Design: DES-STOCK-002\n- Environment: ENV-STOCK-001\n- Depends On: —", 1)
	for _, item := range []struct {
		kind string
		data []byte
	}{{"PRD", prd}, {"INFRA", infra}, {"TDD", []byte(tdd)}, {"TASKS", []byte(tasks)}} {
		if err := platform.Write(root, item.kind, "", item.data); err != nil {
			t.Fatalf("write %s: %v", item.kind, err)
		}
	}
	prdChanged := []byte(strings.Replace(string(prd), "Petugas gudang mencatat perubahan", "Petugas gudang mencatat perubahan audit", 1))
	if err := platform.Write(root, "PRD", platform.Hash(prd), prdChanged); err != nil {
		t.Fatal(err)
	}
	tasksBeforeSync, err := platform.Read(root, "TASKS")
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(Impact(root))
	if err != nil {
		t.Fatal(err)
	}
	output := string(encoded)
	for _, want := range []string{
		`"document":"TDD","entity":"DES-STOCK-001","status":"NEEDS_REVIEW"`,
		`"document":"TDD","entity":"DES-STOCK-002","status":"CURRENT"`,
		`"document":"TASKS","entity":"DEV-STOCK-001","status":"NEEDS_REVIEW"`,
		`"document":"TASKS","entity":"DEV-STOCK-002","status":"CURRENT"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("impact JSON %s does not contain %s", output, want)
		}
	}
	currentTDD, err := platform.Read(root, "TDD")
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteRefreshingDependenciesForPRD(root, "TDD", platform.Hash(currentTDD), platform.Hash(prdChanged), currentTDD); err != nil {
		t.Fatal(err)
	}
	tasksAfterSync, err := platform.Read(root, "TASKS")
	if err != nil || string(tasksAfterSync) != string(tasksBeforeSync) {
		t.Fatalf("sync rewrote unrelated TASKS bytes: err=%v", err)
	}
	encoded, err = json.Marshal(Impact(root))
	if err != nil {
		t.Fatal(err)
	}
	output = string(encoded)
	if strings.Contains(output, `"document":"TDD","entity":"DES-STOCK-001","status":"NEEDS_REVIEW"`) || !strings.Contains(output, `"document":"TASKS","entity":"DEV-STOCK-001","status":"NEEDS_REVIEW"`) {
		t.Fatalf("sync refreshed unrelated documents or left selected TDD stale: %s", output)
	}
}

func TestImpactSeparatesUnknownLinkedEntitiesFromChangedOnes(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	prd := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nStock.\n\n## Scope\nOne stock change.\n")
	tdd := []byte("---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\nLocal.\n\n## Design Decisions\n\n### DES-STOCK-001 — Unknown link\n- Status: PROPOSED\n- Requirements: FR-STOCK-999\n")
	if err := platform.Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "TDD", "", tdd); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(Impact(root))
	if err != nil {
		t.Fatal(err)
	}
	if output := string(encoded); !strings.Contains(output, `"entity":"DES-STOCK-001","status":"UNKNOWN_LINK"`) {
		t.Fatalf("impact JSON %s does not classify the missing link as UNKNOWN_LINK", output)
	}
}

func TestImpactTracksInfrastructureEntitiesThroughEnvironmentLinks(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	prd := []byte("---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nA local service.\n\n## Scope\nDevelopment only.\n")
	infra := []byte("---\nschema_version: 1\ndocument: INFRA\nstatus: DRAFT\nrevision: 1\n---\n# Infrastructure Document\n\n## Environments\n\n### ENV-STOCK-001 — Development\n- State: PLANNED\n- Source: —\n\n#### Purpose\nLocal stock service.\n\n### ENV-STOCK-002 — Test\n- State: PLANNED\n- Source: —\n\n#### Purpose\nIndependent test service.\n\n## Services\n\n### SVC-STOCK-001 — Stock API\n- State: PLANNED\n- Environment: ENV-STOCK-001\n- Source: —\n\n#### Service\nStock API.\n\n### SVC-STOCK-002 — Reporting API\n- State: PLANNED\n- Environment: ENV-STOCK-002\n- Source: —\n\n#### Service\nReport API.\n")
	if err := platform.Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "INFRA", "", infra); err != nil {
		t.Fatal(err)
	}
	currentInfra, err := platform.Read(root, "INFRA")
	if err != nil {
		t.Fatal(err)
	}
	changed := []byte(strings.Replace(string(currentInfra), "Local stock service.", "Shared stock service.", 1))
	if err := platform.Write(root, "INFRA", platform.Hash(currentInfra), changed); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(Impact(root))
	if err != nil {
		t.Fatal(err)
	}
	output := string(encoded)
	for _, want := range []string{
		`"document":"INFRA","entity":"SVC-STOCK-001","status":"NEEDS_REVIEW"`,
		`"document":"INFRA","entity":"SVC-STOCK-002","status":"CURRENT"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("impact JSON %s does not contain %s", output, want)
		}
	}
}

func TestImpactDistinguishesRetiredRequirementFromNewUnfingerprintedLink(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge")
	read := func(kind string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, kind+".md"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	prd := read("PRD")
	tddText := strings.Replace(string(read("TDD")), "## Components and Interfaces", "### DES-STOCK-002 — View history\n- Status: PROPOSED\n- Requirements: FR-STOCK-002\n\n#### Decision\nShow saved history.\n\n## Components and Interfaces", 1)
	if err := platform.Write(root, "PRD", "", prd); err != nil {
		t.Fatal(err)
	}
	if err := platform.Write(root, "TDD", "", []byte(tddText)); err != nil {
		t.Fatal(err)
	}
	currentPRD, err := platform.Read(root, "PRD")
	if err != nil {
		t.Fatal(err)
	}
	changedPRDText := strings.Replace(string(currentPRD), "- Status: CONFIRMED", "- Status: RETIRED", 1)
	changedPRDText = strings.Replace(changedPRDText, "## Nonfunctional Requirements", "### FR-STOCK-003 — Export stock changes\n- Status: CONFIRMED\n- Priority: SHOULD\n- Source: SRC-001#L6\n- Actor: warehouse operator\n\n#### Description\nExport stock changes.\n\n#### Acceptance Criteria\n- AC-STOCK-005: the export lists saved stock changes.\n\n## Nonfunctional Requirements", 1)
	if err := platform.Write(root, "PRD", platform.Hash(currentPRD), []byte(changedPRDText)); err != nil {
		t.Fatal(err)
	}
	currentTDD, err := platform.Read(root, "TDD")
	if err != nil {
		t.Fatal(err)
	}
	changedTDD := []byte(strings.Replace(string(currentTDD), "Requirements: FR-STOCK-002", "Requirements: FR-STOCK-003", 1))
	if err := platform.Write(root, "TDD", platform.Hash(currentTDD), changedTDD); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(Impact(root))
	if err != nil {
		t.Fatal(err)
	}
	output := string(encoded)
	for _, want := range []string{
		`"document":"TDD","entity":"DES-STOCK-001","status":"NEEDS_REVIEW"`,
		`"document":"TDD","entity":"DES-STOCK-002","status":"UNKNOWN_LINK"`,
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("impact JSON %s does not contain %s", output, want)
		}
	}
}
