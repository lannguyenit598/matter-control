package matter

import "testing"

func TestDecisionSet(t *testing.T) {
	first := ContractIssue{ID: "a", Class: "A", Number: "1", Revision: 3, BriefRevision: 1, CommercialReason: "Cost", Locations: []IssueLocation{{Version: "v", Reference: "clause 5"}, {Version: "w", Reference: "annex 2 row 4"}}}
	second := first
	second.ID = "b"
	second.Number = "2"
	second.Revision = 4
	second.DependsOn = "a"
	a := LegalAssignment{D1Approved: true, CurrentBrief: AssignmentRevision{Revision: 1}, History: []AssignmentRevision{{Issue: first}, {Issue: second}}}
	d := Decision{IssueID: "a", IssueRevision: 3, Choice: "REVISE", Terms: "Handover", Reason: "Rent", Alternatives: "July", Conditions: "None", Locations: []string{"clause 5", "annex 2 row 4"}}
	other := d
	other.IssueID = "b"
	other.IssueRevision = 4
	if !a.ValidDecisions([]Decision{d, other}) {
		t.Fatal("valid group")
	}
	other.Terms = "June"
	if a.ValidDecisions([]Decision{d, other}) {
		t.Fatal("conflict")
	}
	other.Choice = "DEFER"
	other.Terms = ""
	if !a.ValidDecisions([]Decision{d, other}) {
		t.Fatal("deferred")
	}
	if a.ValidDecisions([]Decision{d}) {
		t.Fatal("unaccounted issue")
	}
	d.Locations = d.Locations[:1]
	if a.ValidDecisions([]Decision{d, other}) {
		t.Fatal("missing annex")
	}
	d.Choice = "DEFER"
	other.Choice = "KEEP"
	if a.ValidDecisions([]Decision{d, other}) {
		t.Fatal("missing prerequisite")
	}
}

func TestD2ExceptOneAndPendingFact(t *testing.T) {
	a := LegalAssignment{D1Approved: true, CurrentBrief: AssignmentRevision{Revision: 1}}
	var rows []Decision
	for n, id := range []string{"2.1", "3.1", "4.1"} {
		rev := int64(n + 2)
		issue := ContractIssue{ID: id, Number: id, Class: "A", Revision: rev, BriefRevision: 1, CommercialReason: "Rent", Locations: []IssueLocation{{Version: "lease", Reference: id}}}
		d := Decision{IssueID: id, IssueRevision: rev, Choice: "KEEP", Locations: []string{id}, Reason: "Agreed rent", Conditions: "Lease", Terms: "July", Alternatives: "June"}
		if id == "3.1" {
			d.Choice = "DEFER"
			d.Reason = "Excluded by owner"
		}
		if id == "4.1" {
			issue.Escalation = IssueQuestion{Number: "4.1a", Kind: "FACT"}
		}
		rows = append(rows, d)
		a.Apply(AssignmentRevision{Revision: rev, Operation: "issue", Issue: issue})
	}
	if a.ValidDecisions(rows) {
		t.Fatal("accepted missing fact")
	}
	rows[2].Choice = "DEFER"
	rows[2].Reason = "Awaiting evidence"
	if !a.ValidDecisions(rows) {
		t.Fatal("explicit exclusions should allow the independent issue")
	}
	a.Apply(AssignmentRevision{Operation: "decide", Revision: 5, Decisions: DecisionSet{Rows: rows}})
	live := a.CurrentDecisions()
	if len(live) != 1 || live["2.1"].Choice != "KEEP" || len(a.History[3].Decisions.Rows) != 3 {
		t.Fatal("wrong live set or lost exception history")
	}
	stale := append([]Decision(nil), rows...)
	stale[2].IssueRevision--
	if a.ValidDecisions(stale) {
		t.Fatal("accepted stale excluded row")
	}
}
