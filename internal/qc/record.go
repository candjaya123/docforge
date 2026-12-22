package qc

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"docforge/internal/document"
	"docforge/internal/platform"
)

type RecordInput struct {
	Status       string `json:"status"`
	ActualResult string `json:"actual_result"`
	ExecutedBy   string `json:"executed_by"`
	ExecutedAt   string `json:"executed_at"`
	Environment  string `json:"environment"`
	Build        string `json:"build"`
	Evidence     string `json:"evidence"`
}

var sensitiveEvidence = regexp.MustCompile(`(?i)(AKIA[0-9A-Z]{16}|(?:api[_-]?key|secret|password|token)\s*[:=]\s*[^\s"']{8,}|Bearer\s+[A-Za-z0-9._~+/-]{16,}|-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----|eyJ[A-Za-z0-9_-]{12,}\.[A-Za-z0-9_-]{12,}\.[A-Za-z0-9_-]{8,})`)

func Record(root, caseID, expectedHash string, raw []byte) error {
	if len(raw) > 1<<20 {
		return fmt.Errorf("QC record exceeds 1 MiB")
	}
	var in RecordInput
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return fmt.Errorf("invalid QC record: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("invalid QC record: multiple JSON values")
		}
		return fmt.Errorf("invalid QC record: %w", err)
	}
	switch in.Status {
	case "PASS", "FAIL", "BLOCKED", "SKIPPED":
	default:
		return fmt.Errorf("invalid result status")
	}
	if strings.TrimSpace(in.ActualResult) == "" || strings.TrimSpace(in.ExecutedBy) == "" {
		return fmt.Errorf("actual result and actor are required")
	}
	executedAt, err := time.Parse(time.RFC3339, in.ExecutedAt)
	_, offset := executedAt.Zone()
	if err != nil || offset != 0 {
		return fmt.Errorf("execution time must be RFC3339")
	}
	if in.Status == "PASS" || in.Status == "FAIL" {
		if strings.TrimSpace(in.Environment) == "" || strings.TrimSpace(in.Build) == "" || strings.TrimSpace(in.Evidence) == "" {
			return fmt.Errorf("environment, build and evidence are required for PASS/FAIL")
		}
	}
	values := []string{in.ActualResult, in.ExecutedBy, in.ExecutedAt, in.Environment, in.Build, in.Evidence}
	limits := []int{4096, 256, 64, 256, 256, 2048}
	for index, value := range values {
		if len(value) > limits[index] || strings.ContainsAny(value, "\r\n\x00") {
			return fmt.Errorf("QC record fields must be bounded single-line values")
		}
	}
	joined := strings.Join(values, "\n")
	if sensitiveEvidence.MatchString(joined) {
		return fmt.Errorf("QC record contains credential-like data; provide a sanitized reference")
	}
	prd, err := osRead(root, "PRD")
	if err != nil {
		return err
	}
	parsedPRD, err := document.Parse("PRD", prd)
	if err != nil {
		return err
	}
	if parsedPRD.Status != "APPROVED" {
		return fmt.Errorf("PRD_NOT_APPROVED")
	}
	qc, err := osRead(root, "QC")
	if err != nil {
		return err
	}
	if platform.Hash(qc) != expectedHash {
		return fmt.Errorf("stale hash: QC changed since it was read")
	}
	current, err := document.Parse("QC", qc)
	if err != nil {
		return err
	}
	text := string(qc)
	blocksFound := blocks(text)
	found := false
	for _, b := range blocksFound {
		if b[0] != caseID {
			continue
		}
		found = true
		block := b[1]
		prdFingerprint, err := caseSourceFingerprint(parsedPRD.Body, split(field(block, "Requirements")), split(field(block, "Acceptance Criteria")))
		if err != nil {
			return err
		}
		oldStatus := field(block, "Status")
		if oldStatus == "PASS" || oldStatus == "FAIL" || oldStatus == "BLOCKED" || oldStatus == "SKIPPED" {
			prior := []string{"#### Previous Result", "- Status: " + oldStatus}
			for _, key := range []string{"Executed By", "Executed At", "Environment", "Build", "Evidence", "PRD Fingerprint"} {
				value := field(block, key)
				if value != "" {
					prior = append(prior, "- "+key+": "+value)
				}
			}
			if section := sectionBody(block, "Actual Result"); section != "" {
				prior = append(prior, "- Actual Result: "+strings.TrimSpace(section))
			}
			previous := strings.Join(prior, "\n")
			if sectionBody(block, "Previous Result") != "" {
				block = replaceH4Block(block, "Previous Result", strings.TrimPrefix(previous, "#### Previous Result\n"))
			} else {
				block += "\n\n" + previous
			}
		}
		block = replaceSection(block, "Actual Result", in.ActualResult)
		for key, value := range map[string]string{"Status": in.Status, "Actual Result": in.ActualResult, "Executed By": in.ExecutedBy, "Executed At": in.ExecutedAt, "Environment": in.Environment, "Build": in.Build, "Evidence": in.Evidence, "PRD Fingerprint": prdFingerprint} {
			if key == "Actual Result" {
				continue
			}
			re := regexp.MustCompile(`(?m)^- ` + regexp.QuoteMeta(key) + `:.*$`)
			if re.MatchString(block) {
				block = replaceFirstField(block, re, "- "+key+": "+value)
			} else if key != "Status" {
				block = strings.TrimRight(block, "\n") + "\n- " + key + ": " + value + "\n"
			}
		}
		block = strings.TrimRight(block, "\n") + "\n"
		text = strings.Replace(text, b[1], block, 1)
		break
	}
	if !found {
		return fmt.Errorf("QC case %s not found", caseID)
	}
	rev := regexp.MustCompile(`(?m)^revision: ([0-9]+)$`)
	text = rev.ReplaceAllString(text, fmt.Sprintf("revision: %d", current.Revision+1))
	return platform.Write(root, "QC", expectedHash, []byte(text))
}

func replaceSection(block, heading, value string) string {
	if sectionBody(block, heading) == "" {
		return block + "\n\n#### " + heading + "\n" + value
	}
	return replaceH4Block(block, heading, value)
}

func h4Header(heading string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^#### ` + regexp.QuoteMeta(heading) + `\n`)
}
func sectionBody(block, heading string) string {
	re := h4Header(heading)
	loc := re.FindStringIndex(block)
	if loc == nil {
		return ""
	}
	end := len(block)
	next := regexp.MustCompile(`(?m)^#### .+$`).FindAllStringIndex(block[loc[1]:], -1)
	if len(next) > 0 {
		end = loc[1] + next[0][0]
	}
	return strings.TrimSpace(block[loc[1]:end])
}
func replaceH4Block(block, heading, value string) string {
	re := h4Header(heading)
	loc := re.FindStringIndex(block)
	if loc == nil {
		return block + "\n\n#### " + heading + "\n" + value
	}
	end := len(block)
	next := regexp.MustCompile(`(?m)^#### .+$`).FindAllStringIndex(block[loc[1]:], -1)
	if len(next) > 0 {
		end = loc[1] + next[0][0]
	}
	return block[:loc[1]] + value + "\n\n" + block[end:]
}

func replaceFirstField(block string, re *regexp.Regexp, replacement string) string {
	loc := re.FindStringIndex(block)
	if loc == nil {
		return block
	}
	return block[:loc[0]] + replacement + block[loc[1]:]
}
