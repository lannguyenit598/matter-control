package matter

import "slices"

type ReviewFile struct{ ID, Filename, Hash string }
type Finding struct{ Location, Position, Reason string }
type Comparison struct {
	Kind, IssueID, Reason string
	Finding               int
	Rechecked             bool
}
type ReviewInputs struct {
	SplitID, IntakeID    string
	Brief                NeutralBrief
	Files                []ReviewFile
	D1                   Appointment
	Plan                 AssignmentPlan
	Independent, Neutral bool
}
type ReviewPackage struct {
	ID, MatterID, AssignmentID, Reviewer, Reason, Status string
	Revision, WorkspaceRevision, ApprovalRevision        int64
	Inputs                                               ReviewInputs
	Current                                              bool
	Findings                                             []Finding
	Comparisons                                          []Comparison
}

func (p ReviewPackage) Clone() ReviewPackage {
	p.Inputs.Brief.Annexes = slices.Clone(p.Inputs.Brief.Annexes)
	p.Inputs.Brief.Facts.Known = slices.Clone(p.Inputs.Brief.Facts.Known)
	p.Inputs.Brief.Facts.Missing = slices.Clone(p.Inputs.Brief.Facts.Missing)
	p.Inputs.Files = slices.Clone(p.Inputs.Files)
	p.Findings = slices.Clone(p.Findings)
	p.Comparisons = slices.Clone(p.Comparisons)
	return p
}
func (a LegalAssignment) CompleteComparison(rows []Comparison) bool {
	p := a.Round
	original := map[string]bool{}
	for _, r := range a.History {
		if r.Revision <= p.Revision && r.Issue.ID != "" {
			original[r.Issue.ID] = true
		}
	}
	issues := a.Issues()
	if p.Status != "submit" || len(rows) == 0 {
		return false
	}
	pending := map[string]string{}
	for _, i := range issues {
		pending[i.ID] = i.Class
	}
	seen := map[int]bool{}
	for _, r := range rows {
		if !present(r.Reason) {
			return false
		}
		switch r.Kind {
		case "AUTHOR_ONLY":
			if r.Finding != 0 || !r.Rechecked {
				return false
			}
		case "REVIEWER_ONLY":
			if original[r.IssueID] {
				return false
			}
		case "AGREE":
		case "DISAGREE":
			if pending[r.IssueID] == "C" {
				return false
			}
		default:
			return false
		}
		if pending[r.IssueID] == "" {
			return false
		}
		delete(pending, r.IssueID)
		if r.Kind != "AUTHOR_ONLY" {
			if r.Finding < 1 || r.Finding > len(p.Findings) || seen[r.Finding] {
				return false
			}
			seen[r.Finding] = true
		}
	}
	return len(pending) == 0 && len(seen) == len(p.Findings)
}
