package qc

import (
	"docforge/internal/document"
	"fmt"
	"strings"
)

func approvedPRD(body string) string {
	body = strings.ReplaceAll(body, "- Priority: MUST\n", "- Priority: MUST\n- Source: SRC-001\n- Actor: tester\n")
	body = strings.ReplaceAll(body, "- Priority: SHOULD\n", "- Priority: SHOULD\n- Source: SRC-001\n- Actor: tester\n")
	return fmt.Sprintf("---\nschema_version: 1\ndocument: PRD\nstatus: APPROVED\nrevision: 1\napproval:\n  algorithm: sha256-v1\n  actor: tester\n  approved_at: 2026-12-22T00:00:00Z\n  scope: PROJECT\n  content_hash: %s\n---\n%s", document.ApprovalHash([]byte(body)), body)
}
