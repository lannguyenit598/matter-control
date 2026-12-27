package matter

import "testing"

func TestIndependentComparisonCoversFourGroups(t *testing.T) {
	a := LegalAssignment{Round: ReviewPackage{Status: "submit", Revision: 5, Findings: make([]Finding, 3)}}
	for j, id := range []string{"author", "same", "disputed", "new"} {
		rev := int64(j + 1)
		if id == "new" {
			rev = 7
		}
		a.History = append(a.History, AssignmentRevision{Revision: rev, Issue: ContractIssue{ID: id, Class: "B", Revision: rev}})
	}
	rows := []Comparison{
		{Kind: "AUTHOR_ONLY", IssueID: "author", Reason: "Rechecked clause", Rechecked: true},
		{Kind: "AGREE", IssueID: "same", Finding: 1, Reason: "Aligned"},
		{Kind: "DISAGREE", IssueID: "disputed", Finding: 2, Reason: "Refer to D2"},
		{Kind: "REVIEWER_ONLY", IssueID: "new", Finding: 3, Reason: "Added annex"},
	}
	if !a.CompleteComparison(rows) {
		t.Fatal("four complete groups rejected")
	}
	for _, change := range []func([]Comparison){
		func(r []Comparison) { r[0].Rechecked = false },
		func(r []Comparison) { r[3].IssueID = "" },
		func(r []Comparison) { r[3].IssueID, r[1].IssueID = r[1].IssueID, r[3].IssueID },
		func(r []Comparison) { r[3].Finding = 1 },
		func(r []Comparison) { r[3].IssueID = "same" },
	} {
		mutated := append([]Comparison(nil), rows...)
		change(mutated)
		if a.CompleteComparison(mutated) {
			t.Fatal("accepted unreconciled finding")
		}
	}
}
