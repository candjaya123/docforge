package qc

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"docforge/internal/document"
)

// Metrics are derived from the saved PRD and QC documents. Planned coverage,
// executed coverage, and result counts are kept separate so a test plan cannot
// be mistaken for evidence that tests ran.
type Metrics struct {
	RequirementsTotal          int      `json:"requirements_total"`
	RequirementsCovered        int      `json:"requirements_covered"`
	RequirementCoverage        string   `json:"requirement_coverage"`
	AcceptanceCriteriaTotal    int      `json:"acceptance_criteria_total"`
	AcceptanceCriteriaCovered  int      `json:"acceptance_criteria_covered"`
	AcceptanceCriteriaCoverage string   `json:"acceptance_criteria_coverage"`
	CasesTotal                 int      `json:"cases_total"`
	CasesExecuted              int      `json:"cases_executed"`
	ExecutedCoverage           string   `json:"executed_coverage"`
	Pass                       int      `json:"pass"`
	Fail                       int      `json:"fail"`
	Blocked                    int      `json:"blocked"`
	NotTested                  int      `json:"not_tested"`
	Skipped                    int      `json:"skipped"`
	NotApplicable              int      `json:"not_applicable"`
	Stale                      int      `json:"stale"`
	StaleCases                 []string `json:"stale_cases"`
	InvalidResults             int      `json:"invalid_results"`
	PassBuilds                 []string `json:"pass_builds"`
	PassEnvironments           []string `json:"pass_environments"`
	PassRate                   string   `json:"pass_rate"`
}

var headingRE = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — [^\n]+`)
var fieldRE = regexp.MustCompile(`(?m)^- ([A-Za-z][A-Za-z ]*): (.*)$`)
var acRE = regexp.MustCompile(`(?m)^- (AC-[A-Z][A-Z0-9]*-[0-9]{3}):`)

func Coverage(prdText, qcText string) (Metrics, error) {
	prd, err := document.Parse("PRD", []byte(prdText))
	if err != nil {
		return Metrics{}, err
	}
	if prd.Status != "APPROVED" {
		return Metrics{}, fmt.Errorf("PRD_NOT_APPROVED")
	}
	if _, err := document.Parse("QC", []byte(qcText)); err != nil {
		return Metrics{}, err
	}

	m := Metrics{RequirementCoverage: "N/A", AcceptanceCriteriaCoverage: "N/A", ExecutedCoverage: "N/A", PassRate: "N/A"}
	passBuilds := map[string]bool{}
	passEnvironments := map[string]bool{}
	requirements := map[string]bool{}
	acceptance := map[string]bool{}
	acOwners := map[string]string{}
	for _, match := range blocks(prdText) {
		id, body := match[0], match[1]
		if !strings.HasPrefix(id, "FR-") && !strings.HasPrefix(id, "NFR-") && !strings.HasPrefix(id, "BR-") {
			continue
		}
		if field(body, "Status") != "CONFIRMED" {
			continue
		}
		requirements[id] = false
		for _, ac := range acRE.FindAllStringSubmatch(body, -1) {
			acceptance[ac[1]] = false
			acOwners[ac[1]] = id
		}
	}
	m.RequirementsTotal, m.AcceptanceCriteriaTotal = len(requirements), len(acceptance)

	for _, match := range blocks(qcText) {
		caseID, body := match[0], match[1]
		if !strings.HasPrefix(caseID, "TC-") {
			continue
		}
		m.CasesTotal++
		status := field(body, "Status")
		reqs := split(field(body, "Requirements"))
		acs := split(field(body, "Acceptance Criteria"))
		for _, id := range reqs {
			if _, ok := requirements[id]; !ok {
				return Metrics{}, fmt.Errorf("QC_REFERENCE_INVALID: %s references unconfirmed or unknown requirement %s", caseID, id)
			}
		}
		for _, id := range acs {
			if _, ok := acceptance[id]; !ok {
				return Metrics{}, fmt.Errorf("QC_REFERENCE_INVALID: %s references unconfirmed or unknown acceptance criterion %s", caseID, id)
			}
			if !contains(reqs, acOwners[id]) {
				return Metrics{}, fmt.Errorf("QC_REFERENCE_INVALID: %s links %s without its owning requirement %s", caseID, id, acOwners[id])
			}
		}
		if status == "NEEDS_REVIEW" {
			m.Stale++
			m.StaleCases = append(m.StaleCases, caseID)
			continue
		}
		if status == "PASS" || status == "FAIL" || status == "BLOCKED" || status == "SKIPPED" {
			if (status == "PASS" || status == "FAIL") && !validExecution(body) {
				m.InvalidResults++
				continue
			}
			if (status == "BLOCKED" || status == "SKIPPED") && !validAttempt(body) {
				m.InvalidResults++
				continue
			}
			expectedFingerprint, err := caseSourceFingerprint(prd.Body, reqs, acs)
			storedFingerprint := field(body, "PRD Fingerprint")
			if err != nil || !sourceFingerprintRE.MatchString(storedFingerprint) || storedFingerprint != expectedFingerprint {
				m.Stale++
				m.StaleCases = append(m.StaleCases, caseID)
				continue
			}
		}

		// Planning links count toward coverage even when the case has not run.
		if status != "NOT_APPLICABLE" {
			for _, id := range reqs {
				requirements[id] = true
			}
			for _, id := range acs {
				acceptance[id] = true
			}
		}

		switch status {
		case "PASS", "FAIL":
			if !validExecution(body) {
				m.InvalidResults++
				continue
			}
			m.CasesExecuted++
			if status == "PASS" {
				m.Pass++
				passBuilds[field(body, "Build")] = true
				passEnvironments[field(body, "Environment")] = true
			} else {
				m.Fail++
			}
		case "BLOCKED":
			if validAttempt(body) {
				m.CasesExecuted++
			} else {
				m.InvalidResults++
			}
			m.Blocked++
		case "SKIPPED":
			if validAttempt(body) {
				m.CasesExecuted++
			} else {
				m.InvalidResults++
			}
			m.Skipped++
		case "NOT_TESTED", "IN_PROGRESS":
			m.NotTested++
		case "NOT_APPLICABLE":
			m.NotApplicable++
		default:
			return Metrics{}, fmt.Errorf("QC_STATUS_INVALID: %s has status %q", caseID, status)
		}
	}

	for _, covered := range requirements {
		if covered {
			m.RequirementsCovered++
		}
	}
	for _, covered := range acceptance {
		if covered {
			m.AcceptanceCriteriaCovered++
		}
	}
	if m.RequirementsTotal > 0 {
		m.RequirementCoverage = fmt.Sprintf("%d/%d", m.RequirementsCovered, m.RequirementsTotal)
	}
	if m.AcceptanceCriteriaTotal > 0 {
		m.AcceptanceCriteriaCoverage = fmt.Sprintf("%d/%d", m.AcceptanceCriteriaCovered, m.AcceptanceCriteriaTotal)
	}
	if m.CasesTotal > 0 {
		m.ExecutedCoverage = fmt.Sprintf("%d/%d", m.CasesExecuted, m.CasesTotal)
	}
	if m.Pass+m.Fail > 0 {
		m.PassRate = fmt.Sprintf("%d/%d", m.Pass, m.Pass+m.Fail)
	}
	for value := range passBuilds {
		m.PassBuilds = append(m.PassBuilds, value)
	}
	for value := range passEnvironments {
		m.PassEnvironments = append(m.PassEnvironments, value)
	}
	sort.Strings(m.PassBuilds)
	sort.Strings(m.PassEnvironments)
	sort.Strings(m.StaleCases)
	return m, nil
}

func blocks(text string) [][2]string {
	text = document.WithoutFencedCode(text)
	locations := headingRE.FindAllStringSubmatchIndex(text, -1)
	out := make([][2]string, 0, len(locations))
	for i, loc := range locations {
		end := len(text)
		if i+1 < len(locations) {
			end = locations[i+1][0]
		}
		out = append(out, [2]string{text[loc[2]:loc[3]], text[loc[1]:end]})
	}
	return out
}

func field(block, key string) string {
	for _, m := range fieldRE.FindAllStringSubmatch(block, -1) {
		if m[1] == key {
			return strings.TrimSpace(m[2])
		}
	}
	return ""
}

func split(v string) []string {
	if v == "" || v == "—" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func validExecution(block string) bool {
	if !validAttempt(block) || field(block, "Environment") == "" || field(block, "Environment") == "—" || field(block, "Build") == "" || field(block, "Build") == "—" || field(block, "Evidence") == "" || field(block, "Evidence") == "—" {
		return false
	}
	values := []string{sectionBody(block, "Actual Result"), field(block, "Executed By"), field(block, "Environment"), field(block, "Build"), field(block, "Evidence")}
	return !sensitiveEvidence.MatchString(strings.Join(values, "\n"))
}

func validAttempt(block string) bool {
	if sectionBody(block, "Actual Result") == "" {
		return false
	}
	if field(block, "Executed By") == "" || field(block, "Executed By") == "—" || field(block, "Executed At") == "" || field(block, "Executed At") == "—" {
		return false
	}
	executedAt, err := time.Parse(time.RFC3339, field(block, "Executed At"))
	if err != nil {
		return false
	}
	_, offset := executedAt.Zone()
	return offset == 0
}
