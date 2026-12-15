package runner

import (
	"fmt"
	"slices"

	"dingofs-test/internal/cases"
)

type CatalogEntry struct {
	ID           string                      `json:"case_id"`
	Category     string                      `json:"category"`
	Source       string                      `json:"source"`
	Definition   string                      `json:"definition_sha256"`
	Contract     string                      `json:"contract_sha256"`
	Steps        int                         `json:"steps"`
	Required     []string                    `json:"required_checks"`
	Observer     bool                        `json:"observation_only"`
	ProcessFault bool                        `json:"process_fault"`
	FreshClient  bool                        `json:"fresh_client_session"`
	Execution    cases.ExecutionRequirements `json:"execution"`
	Concurrency  casePolicy                  `json:"concurrency"`
	Problems     []string                    `json:"problems,omitempty"`
}

type CatalogReview struct {
	Cases        []CatalogEntry `json:"cases"`
	Count        int            `json:"count"`
	Unreviewed   int            `json:"unreviewed_concurrency"`
	Observations int            `json:"observation_cases"`
	Checks       int            `json:"required_checks"`
	Invalid      int            `json:"invalid_cases"`
}

// CatalogAudit checks static contracts only. It neither probes a cluster nor
// treats a successful compilation as evidence of a successful product test.
func CatalogAudit() CatalogReview {
	return auditCatalog(cases.Catalog())
}

func auditCatalog(catalog []cases.Case) CatalogReview {
	var result CatalogReview
	for _, c := range catalog {
		policy := policyFor(c)
		e := CatalogEntry{ID: c.ID, Source: c.Definition.SourcePath, Category: c.Definition.Category, Definition: c.DefinitionDigest, Contract: c.ContractDigest, Steps: len(c.Definition.Steps), Required: c.Spec.Required, Observer: cases.CrashDiagnosticBoundary(c.ID) != "", ProcessFault: c.Execution.ProcessFault(), FreshClient: cases.RequiresFreshClientSession(c.ID), Execution: c.Execution, Concurrency: policy}
		declared := map[string]string{}
		for _, s := range c.Definition.Steps {
			for _, k := range s.Checks {
				if declared[k] != "" || !slices.Contains(e.Required, k) {
					e.Problems = append(e.Problems, fmt.Sprintf("%s: duplicate or undeclared check %s", s.ID, k))
				}
				declared[k] = s.ID
			}
		}
		for _, k := range e.Required {
			if declared[k] == "" {
				e.Problems = append(e.Problems, "no step for "+k)
			}
		}
		if len(e.Required) == 0 || e.Steps == 0 {
			e.Problems = append(e.Problems, "empty execution contract")
		}
		// A new combination of reusable actions can run without a review
		// only under policyFor's exclusive fallback. Custom workflows must
		// register their lifecycle and concurrency policy explicitly.
		registered, ok := casePolicies[policyKey{c.ID, c.Definition.Version}]
		if !ok && (!c.Reusable() || policy != unreviewedPolicy) {
			e.Problems = append(e.Problems, "missing concurrency review entry")
		} else if ok && !registered.valid() {
			e.Problems = append(e.Problems, "invalid concurrency review entry")
		}
		if policy.Mode == parallelMode && (e.ProcessFault || usesRemountRunner(caseTask{Case: c}) || slices.Contains(e.Execution.Capabilities, "client.role-restart")) {
			e.Problems = append(e.Problems, "lifecycle change cannot run in parallel")
		}
		if len(e.Problems) > 0 {
			result.Invalid++
		}
		if policy.Reason == unreviewedReason {
			result.Unreviewed++
		}
		if e.Observer {
			result.Observations++
		}
		result.Cases = append(result.Cases, e)
		result.Count++
		result.Checks += len(e.Required)
	}
	return result
}
