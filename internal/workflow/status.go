package workflow

import (
	"os"
	"path/filepath"

	"docforge/internal/document"
	"docforge/internal/platform"
	"docforge/internal/project"
	"docforge/internal/qc"
	"docforge/internal/validation"
)

type DocumentState struct {
	Kind   string `json:"kind"`
	Status string `json:"status"`
	Valid  bool   `json:"valid"`
	Detail string `json:"detail,omitempty"`
}
type Status struct {
	ProjectRoot string          `json:"project_root"`
	Documents   []DocumentState `json:"documents"`
	Readiness   string          `json:"readiness"`
	Blockers    []string        `json:"blockers"`
	Impact      []ImpactItem    `json:"impact"`
}

func Inspect(root string) Status {
	result := Status{ProjectRoot: root, Readiness: "NOT_READY"}
	docDir := filepath.Join(root, ".docforge")
	if info, err := os.Lstat(docDir); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		if err == nil {
			err = os.ErrInvalid
		}
		result.Readiness = "BLOCKED"
		result.Blockers = append(result.Blockers, "unsafe or missing .docforge directory: "+err.Error())
		return result
	}
	projectDiagnostics, validationErr := validation.Project(root)
	if validationErr != nil {
		result.Readiness = "BLOCKED"
		result.Blockers = append(result.Blockers, "project validation failed: "+validationErr.Error())
	} else if len(projectDiagnostics) > 0 {
		result.Readiness = "BLOCKED"
		for _, diagnostic := range projectDiagnostics {
			result.Blockers = append(result.Blockers, "validation: "+diagnostic)
		}
	}
	hasApprovedPRD := false
	for _, kind := range []string{"PRD", "TDD", "INFRA", "TASKS", "QC"} {
		path := filepath.Join(docDir, kind+".md")
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: "ABSENT"})
			continue
		}
		if err != nil {
			result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: "ERROR", Detail: err.Error()})
			continue
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: "INVALID", Detail: "document path must be a regular file, not a symlink"})
			continue
		}
		data, err := platform.Read(root, kind)
		if err != nil {
			result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: "ERROR", Detail: err.Error()})
			continue
		}
		parsed, err := document.Parse(kind, data)
		if err != nil {
			result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: "INVALID", Detail: err.Error()})
			continue
		}
		result.Documents = append(result.Documents, DocumentState{Kind: kind, Status: parsed.Status, Valid: true})
		if kind == "PRD" && parsed.Status == "APPROVED" {
			hasApprovedPRD = true
		}
	}
	if !hasApprovedPRD {
		result.Blockers = append(result.Blockers, "approved PRD is required")
		return result
	}

	if result.Readiness != "BLOCKED" {
		result.Readiness = "READY_FOR_RELEASE_REVIEW"
	}
	result.Impact = Impact(root)
	prd, pErr := platform.Read(root, "PRD")
	qcDoc, qErr := platform.Read(root, "QC")
	if pErr != nil || qErr != nil {
		result.Readiness = "BLOCKED"
		result.Blockers = append(result.Blockers, "approved PRD and QC document are required")
		return result
	}
	if metrics, err := qc.Coverage(string(prd), string(qcDoc)); err != nil {
		result.Readiness = "BLOCKED"
		result.Blockers = append(result.Blockers, err.Error())
		return result
	} else {
		settings, settingsErr := project.ReadSettings(root)
		if settingsErr != nil {
			result.Readiness = "BLOCKED"
			result.Blockers = append(result.Blockers, "project QC target is unavailable: "+settingsErr.Error())
		} else if settings.QCTargetBuild == "" {
			result.Readiness = "BLOCKED"
			result.Blockers = append(result.Blockers, "QC target build is not configured")
		} else if len(metrics.PassBuilds) != 1 || metrics.PassBuilds[0] != settings.QCTargetBuild || len(metrics.PassEnvironments) != 1 || metrics.PassEnvironments[0] != settings.QCTarget {
			result.Readiness = "BLOCKED"
			result.Blockers = append(result.Blockers, "QC PASS results do not match the configured target environment and build")
		}
		for _, item := range result.Impact {
			if item.Status != "CURRENT" {
				result.Readiness = "BLOCKED"
				result.Blockers = append(result.Blockers, item.Document+" needs review: "+item.Reason)
			}
		}
		if metrics.RequirementsTotal == 0 || metrics.AcceptanceCriteriaTotal == 0 || metrics.RequirementsCovered < metrics.RequirementsTotal || metrics.AcceptanceCriteriaCovered < metrics.AcceptanceCriteriaTotal {
			result.Readiness = "BLOCKED"
			result.Blockers = append(result.Blockers, "approved requirements and acceptance criteria are not fully covered")
		}
		if metrics.CasesTotal == 0 || metrics.Fail > 0 || metrics.Blocked > 0 || metrics.NotTested > 0 || metrics.Skipped > 0 || metrics.NotApplicable > 0 || metrics.Stale > 0 || metrics.InvalidResults > 0 || metrics.Pass == 0 || metrics.Pass != metrics.CasesExecuted {
			result.Readiness = "BLOCKED"
			result.Blockers = append(result.Blockers, "QC has results that are not current, evidenced PASS")
		}
	}
	result.Blockers = append(result.Blockers, "human release approval is still required")
	return result
}
