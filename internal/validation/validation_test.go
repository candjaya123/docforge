package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docforge/internal/project"
)

func TestValidFixtureHasNoDanglingReferences(t *testing.T) {
	root := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid")
	got, err := Project(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("diagnostics=%v", got)
	}
}
func TestInvalidQCReportsMissingReference(t *testing.T) {
	root := t.TempDir()
	fixture := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge")
	if err := os.Mkdir(filepath.Join(root, ".docforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"project.yaml", "PRD.md"} {
		b, e := os.ReadFile(filepath.Join(fixture, f))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(root, ".docforge", f), b, 0o600); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "skill", "invalid", "QC-dangling-reference.md"))
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, ".docforge", "QC.md"), b, 0o600); e != nil {
		t.Fatal(e)
	}
	got, err := Project(root)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(got, " "), "REFERENCE_MISSING") {
		t.Fatalf("diagnostics=%v", got)
	}
}

func TestProjectRejectsUnknownYAMLFields(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Test"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".docforge", "project.yaml")
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	config = append(config, []byte("unknown_core_field: true\n")...)
	if err := os.WriteFile(path, config, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Project(root); err == nil || !strings.Contains(err.Error(), "unknown_core_field") {
		t.Fatalf("unknown field error=%v", err)
	}
}

func TestUnicodeProjectNameHasValidPortableSlug(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Café Inventori"); err != nil {
		t.Fatal(err)
	}
	diagnostics, err := Project(root)
	if err != nil || len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v err=%v", diagnostics, err)
	}
}

func TestProjectReportsEscapingSourcePath(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Test"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".docforge", "project.yaml")
	config, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(config), "sources: []", "sources:\n  - id: SRC-001\n    path: ../../outside/brief.md\n    kind: requirement\n    classification: internal", 1)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Project(root)
	if err != nil || !strings.Contains(strings.Join(got, " "), "SOURCE_PATH_ESCAPE: SRC-001") {
		t.Fatalf("diagnostics=%v err=%v", got, err)
	}
}

func TestProjectRejectsWrongEntityKindInDocument(t *testing.T) {
	root := t.TempDir()
	if _, err := project.Init(root, "Test"); err != nil {
		t.Fatal(err)
	}
	prd := "---\nschema_version: 1\ndocument: PRD\nstatus: DRAFT\nrevision: 1\n---\n# Product Requirements Document\n\n## Context\nx\n## Scope\ny\n\n### FR-STOCK-001 — Stock\n- Status: CONFIRMED\n- Priority: MUST\n\n#### Acceptance Criteria\n- AC-STOCK-001: updates stock\n"
	tdd := "---\nschema_version: 1\ndocument: TDD\nstatus: DRAFT\nrevision: 1\n---\n# Technical Design Document\n\n## Technical Context\nx\n## Design Decisions\ny\n\n### FR-STOCK-001 — Duplicate\n- Requirements: FR-STOCK-001\n\n#### Decision\nx\n"
	for kind, body := range map[string]string{"PRD": prd, "TDD": tdd} {
		if err := os.WriteFile(filepath.Join(root, ".docforge", kind+".md"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	diagnostics, err := Project(root)
	if err != nil || !strings.Contains(strings.Join(diagnostics, " "), "ID_INVALID_KIND: FR-STOCK-001 does not belong in TDD") {
		t.Fatalf("diagnostics=%v err=%v", diagnostics, err)
	}
}

func TestProjectRejectsWrongReferenceKindsAndAcceptanceOwners(t *testing.T) {
	fixture := filepath.Join("..", "..", "tests", "fixtures", "skill", "valid", ".docforge")
	copyFixture := func(t *testing.T) string {
		t.Helper()
		root := t.TempDir()
		docDir := filepath.Join(root, ".docforge")
		if err := os.MkdirAll(docDir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"project.yaml", "PRD.md", "TDD.md", "INFRA.md", "TASKS.md", "QC.md"} {
			data, err := os.ReadFile(filepath.Join(fixture, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(docDir, name), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(docDir, "inputs"), 0o700); err != nil {
			t.Fatal(err)
		}
		source, err := os.ReadFile(filepath.Join(fixture, "inputs", "brief.md"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(docDir, "inputs", "brief.md"), source, 0o600); err != nil {
			t.Fatal(err)
		}
		return root
	}

	t.Run("requirements must link to PRD requirement IDs", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "TDD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "Requirements: FR-STOCK-001, FR-STOCK-002, BR-STOCK-001", "Requirements: ENV-STOCK-001", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "REFERENCE_KIND_INVALID: TDD DES-STOCK-001.Requirements -> ENV-STOCK-001") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("acceptance criteria must belong to a linked requirement", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "QC.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "Requirements: FR-STOCK-001, BR-STOCK-001\n- Acceptance Criteria: AC-STOCK-002, AC-STOCK-004", "Requirements: FR-STOCK-001\n- Acceptance Criteria: AC-STOCK-004", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "AC_OWNER_INVALID: TC-STOCK-002 -> AC-STOCK-004") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("placeholder on a required field remains a readiness gap", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "PRD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "Source: SRC-001#L3-L4", "Source: —", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "FIELD_UNRESOLVED: FR-STOCK-001 Source") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("missing entity content remains a readiness gap", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "PRD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "#### Description\nPetugas gudang mencatat perubahan kuantitas satu barang beserta alasan. Jumlah perubahan tidak boleh nol.\n", "#### Description\n", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "ENTITY_CONTENT_MISSING: FR-STOCK-001 Description") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("confirmed requirement needs a real AC ID and outcome", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "PRD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "- AC-STOCK-001: Penyesuaian dengan jumlah bukan nol dan alasan tersimpan serta mengubah saldo barang sebesar jumlah itu.", "- prose only: Penyesuaian tersimpan.\n```markdown\n- AC-FAKE-001: heading dalam contoh bukan AC aktif\n```", 1)
		changed = strings.Replace(changed, "- AC-STOCK-002: Penyesuaian berjumlah nol ditolak tanpa mengubah saldo barang.", "- prose only: Jumlah nol ditolak.", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "AC_REQUIRED: FR-STOCK-001") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("placeholder AC outcome remains a readiness gap", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "PRD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.Replace(string(data), "- AC-STOCK-001: Penyesuaian dengan jumlah bukan nol dan alasan tersimpan serta mengubah saldo barang sebesar jumlah itu.", "- AC-STOCK-001: TBD", 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "AC_CONTENT_UNRESOLVED: FR-STOCK-001 AC-STOCK-001") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})

	t.Run("exempt NFR needs a concrete exemption reason", func(t *testing.T) {
		root := copyFixture(t)
		path := filepath.Join(root, ".docforge", "PRD.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		block := "### NFR-STOCK-001 — Availability\n- Status: CONFIRMED\n- Priority: SHOULD\n- Source: SRC-001#L1-L6\n- Testability: EXEMPT\n- Exemption Reason: —\n\n#### Description\nNo availability target was provided by the source.\n\n"
		changed := strings.Replace(string(data), "## Nonfunctional Requirements\n", "## Nonfunctional Requirements\n\n"+block, 1)
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Project(root)
		if err != nil || !strings.Contains(strings.Join(got, " "), "FIELD_UNRESOLVED: NFR-STOCK-001 Exemption Reason PRD") {
			t.Fatalf("diagnostics=%v err=%v", got, err)
		}
	})
}
