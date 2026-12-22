package qc

import (
	"fmt"
	"regexp"
	"strings"

	"docforge/internal/document"
	"docforge/internal/platform"
)

// Sync refreshes a QC document's PRD dependency and moves only cases whose
// linked PRD content changed to NEEDS_REVIEW, retaining the old result.
func Sync(root, expectedHash string, candidate []byte) error {
	prdBytes, err := platform.Read(root, "PRD")
	if err != nil {
		return err
	}
	prd, err := document.Parse("PRD", prdBytes)
	if err != nil {
		return err
	}
	if prd.Status != "APPROVED" {
		return fmt.Errorf("PRD_NOT_APPROVED")
	}
	current, err := platform.Read(root, "QC")
	if err != nil {
		return err
	}
	if platform.Hash(current) != expectedHash {
		return fmt.Errorf("stale hash: QC changed since it was read")
	}
	currentDoc, err := document.Parse("QC", current)
	if err != nil {
		return err
	}
	candidateDoc, err := document.Parse("QC", candidate)
	if err != nil {
		return fmt.Errorf("candidate invalid: %w", err)
	}
	text := string(candidate)
	for _, oldItem := range blocks(string(current)) {
		caseID, oldBlock := oldItem[0], oldItem[1]
		if !strings.HasPrefix(caseID, "TC-") {
			continue
		}
		status := field(oldBlock, "Status")
		if status != "PASS" && status != "FAIL" && status != "BLOCKED" && status != "SKIPPED" {
			continue
		}
		if (status == "PASS" || status == "FAIL") && !validExecution(oldBlock) {
			return fmt.Errorf("QC_RESULT_INVALID: %s does not have a complete current execution record", caseID)
		}
		if (status == "BLOCKED" || status == "SKIPPED") && !validAttempt(oldBlock) {
			return fmt.Errorf("QC_RESULT_INVALID: %s does not have a complete current attempt", caseID)
		}
		fingerprint, fingerprintErr := caseSourceFingerprint(prd.Body, split(field(oldBlock, "Requirements")), split(field(oldBlock, "Acceptance Criteria")))
		if fingerprintErr != nil || field(oldBlock, "PRD Fingerprint") != fingerprint {
			found := false
			for _, nextItem := range blocks(text) {
				if nextItem[0] != caseID {
					continue
				}
				invalidated := invalidateCase(nextItem[1], oldBlock, caseID)
				text = strings.Replace(text, nextItem[1], invalidated, 1)
				found = true
				break
			}
			if !found {
				return fmt.Errorf("QC_SYNC_CASE_REMOVED: %s has a result that must be preserved", caseID)
			}
		}
	}
	if candidateDoc.Revision <= currentDoc.Revision {
		revision := regexp.MustCompile(`(?m)^revision: [0-9]+$`)
		text = revision.ReplaceAllString(text, fmt.Sprintf("revision: %d", currentDoc.Revision+1))
	}
	if _, err := document.Parse("QC", []byte(text)); err != nil {
		return fmt.Errorf("synced candidate invalid: %w", err)
	}
	return platform.WriteRefreshingDependenciesForPRD(root, "QC", expectedHash, platform.Hash(prdBytes), []byte(text))
}

func invalidateCase(block, oldBlock, caseID string) string {
	status := field(oldBlock, "Status")
	prior := []string{"- Status: " + status}
	for _, key := range []string{"Executed By", "Executed At", "Environment", "Build", "Evidence", "PRD Fingerprint"} {
		value := field(oldBlock, key)
		if value != "" {
			prior = append(prior, "- "+key+": "+value)
		}
	}
	if expected := sectionBody(oldBlock, "Expected Result"); expected != "" {
		prior = append(prior, "- Expected Result: "+strings.TrimSpace(expected))
	}
	if actual := sectionBody(oldBlock, "Actual Result"); actual != "" {
		prior = append(prior, "- Actual Result: "+strings.TrimSpace(actual))
	}
	linkedIDs := append(split(field(oldBlock, "Requirements")), split(field(oldBlock, "Acceptance Criteria"))...)
	prior = append(prior, fmt.Sprintf("- Stale Reason: case %s linked PRD source changed: %s", caseID, strings.Join(linkedIDs, ", ")))
	previous := strings.Join(prior, "\n")
	if sectionBody(block, "Previous Result") != "" {
		block = replaceH4Block(block, "Previous Result", previous)
	} else {
		block += "\n\n#### Previous Result\n" + previous
	}
	block = replaceSection(block, "Actual Result", "Not executed; prior result is in Previous Result.")
	for key, value := range map[string]string{
		"Status": "NEEDS_REVIEW", "Executed By": "—", "Executed At": "—",
		"Environment": "—", "Build": "—", "Evidence": "—", "PRD Fingerprint": "—",
	} {
		re := regexp.MustCompile(`(?m)^- ` + regexp.QuoteMeta(key) + `:.*$`)
		if re.MatchString(block) {
			block = replaceFirstField(block, re, "- "+key+": "+value)
		} else {
			block = strings.TrimRight(block, "\n") + "\n- " + key + ": " + value + "\n"
		}
	}
	return strings.TrimRight(block, "\n") + "\n"
}
