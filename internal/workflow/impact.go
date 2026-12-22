package workflow

import (
	"fmt"
	"os"

	"docforge/internal/document"
	"docforge/internal/platform"
)

type ImpactItem struct {
	Document string `json:"document"`
	Entity   string `json:"entity,omitempty"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
}

func Impact(root string) []ImpactItem {
	prd, err := platform.Read(root, "PRD")
	if err != nil {
		return []ImpactItem{{Document: "PRD", Status: "BLOCKED", Reason: "PRD missing"}}
	}
	current := platform.Hash(prd)
	out := []ImpactItem{}
	sourceCache := map[string]document.Document{"PRD": {}}
	prdDoc, prdErr := document.Parse("PRD", prd)
	if prdErr == nil {
		sourceCache["PRD"] = prdDoc
	}
	for _, kind := range []string{"TDD", "INFRA", "TASKS", "QC"} {
		data, err := platform.Read(root, kind)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			out = append(out, ImpactItem{Document: kind, Status: "ERROR", Reason: err.Error()})
			continue
		}
		parsed, err := document.Parse(kind, data)
		if err != nil {
			out = append(out, ImpactItem{Document: kind, Status: "INVALID", Reason: err.Error()})
			continue
		}
		if kind == "TDD" || kind == "TASKS" || kind == "INFRA" {
			entityStatus := impactByEntity(root, kind, parsed, &sourceCache)
			if len(entityStatus) > 0 {
				if kind == "INFRA" {
					out = append(out, impactByDocument(kind, parsed.DependencyFingerprints["PRD"], current))
				}
				out = append(out, entityStatus...)
				continue
			}
		}
		out = append(out, impactByDocument(kind, parsed.DependencyFingerprints["PRD"], current))
	}
	return out
}

func impactByDocument(kind, fingerprint, current string) ImpactItem {
	if fingerprint == "" {
		return ImpactItem{Document: kind, Status: "NEEDS_REVIEW", Reason: "PRD dependency fingerprint is missing"}
	}
	if fingerprint != current {
		return ImpactItem{Document: kind, Status: "NEEDS_REVIEW", Reason: fmt.Sprintf("PRD changed from %s to %s", fingerprint, current)}
	}
	return ImpactItem{Document: kind, Status: "CURRENT", Reason: "PRD fingerprint matches"}
}

func impactByEntity(root, kind string, parsed document.Document, sourceCache *map[string]document.Document) []ImpactItem {
	references := document.EntityReferences(parsed.Body)
	out := make([]ImpactItem, 0, len(references))
	for entityID, refs := range references {
		if len(refs) == 0 {
			continue
		}
		item := ImpactItem{Document: kind, Entity: entityID, Status: "CURRENT", Reason: "linked entity fingerprints match"}
		for _, ref := range refs {
			sourceKind := document.KindForEntityID(ref)
			if sourceKind == "" {
				continue
			}
			source, exists := (*sourceCache)[sourceKind]
			if !exists {
				data, err := platform.Read(root, sourceKind)
				if err != nil {
					item.Status = "UNKNOWN_LINK"
					item.Reason = fmt.Sprintf("linked entity %s cannot be read: %v", ref, err)
					continue
				}
				source, err = document.Parse(sourceKind, data)
				if err != nil {
					item.Status = "UNKNOWN_LINK"
					item.Reason = fmt.Sprintf("linked document %s is invalid: %v", sourceKind, err)
					continue
				}
				(*sourceCache)[sourceKind] = source
			}
			actual, exists := document.EntityFingerprint(source.Body, ref)
			if !exists {
				item.Status = "UNKNOWN_LINK"
				item.Reason = fmt.Sprintf("linked entity %s is missing", ref)
				continue
			}
			if expected := parsed.DependencyFingerprints[ref]; expected == "" {
				item.Status = "UNKNOWN_LINK"
				item.Reason = fmt.Sprintf("fingerprint for linked entity %s is missing", ref)
			} else if expected != actual && item.Status != "UNKNOWN_LINK" {
				item.Status = "NEEDS_REVIEW"
				item.Reason = fmt.Sprintf("linked entity %s changed", ref)
			}
		}
		out = append(out, item)
	}
	return out
}
