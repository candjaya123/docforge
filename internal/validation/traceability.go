package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"docforge/internal/document"
)

type CaseTrace struct {
	ID     string `json:"id"`
	Status string `json:"declared_status"`
}

type AcceptanceTrace struct {
	ID    string      `json:"id"`
	Text  string      `json:"text"`
	Cases []CaseTrace `json:"cases"`
}

type RequirementTrace struct {
	ID                 string            `json:"id"`
	Title              string            `json:"title"`
	Status             string            `json:"status"`
	AcceptanceCriteria []AcceptanceTrace `json:"acceptance_criteria"`
}

type TraceabilityReport struct {
	Requirements []RequirementTrace `json:"requirements"`
}

var traceHeading = regexp.MustCompile(`(?m)^### ([A-Z][A-Z0-9]*-[A-Z][A-Z0-9]{1,19}-[0-9]{3}) — ([^\n]+)`)
var traceField = regexp.MustCompile(`(?m)^- ([A-Za-z][A-Za-z ]*): (.*)$`)
var traceAC = regexp.MustCompile(`(?m)^- (AC-[A-Z][A-Z0-9]*-[0-9]{3}): ([^\n]+)$`)

func Traceability(root string) (TraceabilityReport, error) {
	prdBytes, err := readDocument(root, "PRD")
	if err != nil {
		return TraceabilityReport{}, err
	}
	prdText := document.WithoutFencedCode(string(prdBytes))
	if _, err := document.Parse("PRD", prdBytes); err != nil {
		return TraceabilityReport{}, err
	}
	report := TraceabilityReport{Requirements: []RequirementTrace{}}
	owners := map[string]int{}
	for _, block := range traceBlocks(prdText) {
		id, body := block[0], block[1]
		if !strings.HasPrefix(id, "FR-") && !strings.HasPrefix(id, "NFR-") && !strings.HasPrefix(id, "BR-") {
			continue
		}
		req := RequirementTrace{ID: id, Title: traceTitle(body), Status: traceFieldValue(body, "Status"), AcceptanceCriteria: []AcceptanceTrace{}}
		for _, match := range traceAC.FindAllStringSubmatch(body, -1) {
			owners[match[1]] = len(report.Requirements)
			req.AcceptanceCriteria = append(req.AcceptanceCriteria, AcceptanceTrace{ID: match[1], Text: strings.TrimSpace(match[2]), Cases: []CaseTrace{}})
		}
		report.Requirements = append(report.Requirements, req)
	}

	qcBytes, err := readDocument(root, "QC")
	if os.IsNotExist(err) {
		return report, nil
	}
	if err != nil {
		return TraceabilityReport{}, err
	}
	if _, err := document.Parse("QC", qcBytes); err != nil {
		return TraceabilityReport{}, err
	}
	for _, block := range traceBlocks(document.WithoutFencedCode(string(qcBytes))) {
		caseID, body := block[0], block[1]
		if !strings.HasPrefix(caseID, "TC-") {
			continue
		}
		caseTrace := CaseTrace{ID: caseID, Status: traceFieldValue(body, "Status")}
		for _, acID := range splitTrace(traceFieldValue(body, "Acceptance Criteria")) {
			reqIndex, ok := owners[acID]
			if !ok {
				continue
			}
			if !containsTrace(splitTrace(traceFieldValue(body, "Requirements")), report.Requirements[reqIndex].ID) {
				continue
			}
			for index := range report.Requirements[reqIndex].AcceptanceCriteria {
				if report.Requirements[reqIndex].AcceptanceCriteria[index].ID == acID {
					report.Requirements[reqIndex].AcceptanceCriteria[index].Cases = append(report.Requirements[reqIndex].AcceptanceCriteria[index].Cases, caseTrace)
				}
			}
		}
	}
	return report, nil
}

func readDocument(root, kind string) ([]byte, error) {
	dir := filepath.Join(root, ".docforge")
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe .docforge directory")
	}
	path := filepath.Join(dir, kind+".md")
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe %s document path", kind)
	}
	return os.ReadFile(path)
}

func traceBlocks(text string) [][2]string {
	locations := traceHeading.FindAllStringSubmatchIndex(text, -1)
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

func traceTitle(body string) string {
	match := traceHeading.FindStringSubmatch(body)
	if len(match) > 2 {
		return match[2]
	}
	return ""
}

func traceFieldValue(body, key string) string {
	for _, match := range traceField.FindAllStringSubmatch(body, -1) {
		if match[1] == key {
			return strings.TrimSpace(match[2])
		}
	}
	return ""
}

func splitTrace(value string) []string {
	if value == "" || value == "—" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}

func containsTrace(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
