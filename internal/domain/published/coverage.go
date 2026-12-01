package published

import "fmt"

// EvaluateCoverage checks that every published operation is sent or excluded. ops is testdata/published_api.txt, claims
// testdata/published_operations.txt, exclusions testdata/published_excluded.txt, and sent maps each claimed symbol
// (Family.Method) to every request recorded when the coverage test called it (its synthesized and argument-table calls).
//
// It returns no problems exactly when: every operation of ops is claimed or excluded and not both; every claimed or
// excluded id is an operation of ops; every exclusion has a non-empty reason; and for every claim, some request in
// sent[claim.Symbol] has the claimed operation in Match(ops, request). Each problem's Subject is the operation id, and its
// Detail names the symbol where one is involved. The order of problems is sorted by Subject, then Detail.
func EvaluateCoverage(ops []Operation, claims []Claim, exclusions []Exclusion, sent map[string][]Request) []Problem {
	var out []Problem
	published := map[string]bool{}
	for _, op := range ops {
		published[op.ID] = true
	}
	claimed := map[string]bool{}
	for _, c := range claims {
		claimed[c.OperationID] = true
	}
	excluded := map[string]bool{}
	for _, e := range exclusions {
		excluded[e.OperationID] = true
		switch {
		case !published[e.OperationID]:
			out = append(out, Problem{Subject: e.OperationID, Detail: "excluded in published_excluded.txt, but it is not a published operation"})
		case e.Reason == "":
			out = append(out, Problem{Subject: e.OperationID, Detail: "excluded without a reason"})
		}
	}
	for _, op := range ops {
		switch {
		case claimed[op.ID] && excluded[op.ID]:
			out = append(out, Problem{Subject: op.ID, Detail: "both claimed in published_operations.txt and excluded in published_excluded.txt"})
		case !claimed[op.ID] && !excluded[op.ID]:
			out = append(out, Problem{Subject: op.ID, Detail: "neither sent by a claimed method (published_operations.txt) nor excluded (published_excluded.txt)"})
		}
	}
	for _, c := range claims {
		if !published[c.OperationID] {
			out = append(out, Problem{Subject: c.OperationID, Detail: fmt.Sprintf("claimed by %s, but it is not a published operation", c.Symbol)})
			continue
		}
		reqs := sent[c.Symbol]
		found := false
		for _, r := range reqs {
			for _, m := range Match(ops, r) {
				if m.ID == c.OperationID {
					found = true
				}
			}
			if found {
				break
			}
		}
		if !found {
			detail := fmt.Sprintf("claimed by %s, but none of its %d recorded requests is this operation", c.Symbol, len(reqs))
			for _, r := range reqs {
				q := ""
				if r.RawQuery != "" {
					q = "?" + r.RawQuery
				}
				var ids []string
				for _, m := range Match(ops, r) {
					ids = append(ids, m.ID)
				}
				detail += fmt.Sprintf("; %s %s%s is %v", r.Method, r.Path, q, ids)
			}
			out = append(out, Problem{Subject: c.OperationID, Detail: detail})
		}
	}
	sortProblems(out)
	return out
}
