package matter

import "testing"

func TestDispatchIdentity(t *testing.T) {
	d := Dispatch{Purpose: "Negotiation", Recipients: []string{"b@example.test"}, Files: []string{"file"}, Summary: "Risk", Visual: true, Names: true, Annexes: true}
	f := CheckedFile{After: "file", Hash: "hash", Tracked: true}
	if !d.Eligible([]CheckedFile{f}) {
		t.Fatal("verified package")
	}
	changed := d
	changed.Recipients = []string{"c@example.test"}
	if d.SameEnvelope(changed) {
		t.Fatal("recipient changed")
	}
	changed = d
	changed.Files = []string{"next"}
	if d.SameEnvelope(changed) || changed.Eligible([]CheckedFile{f}) {
		t.Fatal("version changed")
	}
	f.Personal = []string{"footer"}
	if d.Eligible([]CheckedFile{f}) {
		t.Fatal("privacy review required")
	}
	d.PersonalReviewed = true
	f.Internal = []string{"comments"}
	if d.Eligible([]CheckedFile{f}) {
		t.Fatal("internal marker")
	}
}

func TestDispatchManualReviewAndVersionSummary(t *testing.T) {
	d := Dispatch{Purpose: "Final", Recipients: []string{"b@example.test"}, Files: []string{"doc", "sheet"}, Summary: "Check", Names: true, Annexes: true, Visual: true}
	files := []CheckedFile{{After: "doc", Hash: "a"}, {After: "sheet", Hash: "b", Uninspected: []string{"worksheet layout and formulas"}}}
	if d.Eligible(files) {
		t.Fatal("missing spreadsheet review")
	}
	d.Manual = true
	if !d.Eligible(files) {
		t.Fatal("manual review missing")
	}
	files[0].Unreadable = true
	if d.Eligible(files) {
		t.Fatal("manual review bypassed unreadable document")
	}
	a := LegalAssignment{History: []AssignmentRevision{
		{Issue: ContractIssue{ID: "a", Class: "A", Number: "1", Question: "Rent?"}},
		{Issue: ContractIssue{ID: "b", Class: "B", Number: "2", Question: "Rejected?"}},
		{Decisions: DecisionSet{Rows: []Decision{{IssueID: "a", Choice: "KEEP", Reason: "Costs", Terms: "July"}, {IssueID: "b", Choice: "REJECT"}}}},
	}}
	if a.RiskSummary("Review") != "1 · A · Rent? · KEEP · July · Costs\nReview" {
		t.Fatal("wrong internal summary")
	}
}
