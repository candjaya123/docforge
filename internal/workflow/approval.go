package workflow

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"docforge/internal/document"
	"docforge/internal/platform"
)

func Approve(root, kind, scope, actor, expectedHash string) error {
	if scope == "" || actor == "" {
		return fmt.Errorf("approval scope and actor are required")
	}
	if kind == "QC" && scope != "QC_PLAN" {
		return fmt.Errorf("QC approval scope must be QC_PLAN")
	}
	current, err := platform.Read(root, kind)
	if err != nil {
		return err
	}
	if platform.Hash(current) != expectedHash {
		return fmt.Errorf("stale hash: document changed since review")
	}
	parsed, err := document.Parse(kind, current)
	if err != nil {
		return err
	}
	if parsed.Status == "APPROVED" {
		return fmt.Errorf("document is already approved")
	}
	if strings.ContainsAny(actor+scope, "\r\n") {
		return fmt.Errorf("approval metadata must be single-line")
	}
	headEnd := strings.Index(string(current), "\n---\n")
	if headEnd < 0 {
		return fmt.Errorf("invalid frontmatter")
	}
	head := string(current[:headEnd])
	body := parsed.Body
	head = strings.Replace(head, "status: "+parsed.Status, "status: APPROVED", 1)
	rev := regexp.MustCompile(`(?m)^revision: [0-9]+$`)
	head = rev.ReplaceAllString(head, fmt.Sprintf("revision: %d", parsed.Revision+1))
	approval := fmt.Sprintf("\napproval:\n  algorithm: sha256-v1\n  actor: %q\n  approved_at: %s\n  scope: %q\n  content_hash: %s", actor, time.Now().UTC().Format(time.RFC3339), scope, document.ApprovalHashFor(kind, scope, body))
	candidate := []byte(head + approval + "\n---\n" + string(body))
	return platform.Write(root, kind, expectedHash, candidate)
}
