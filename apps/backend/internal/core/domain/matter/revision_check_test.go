package matter

import "testing"

func TestRevisionCoverage(t *testing.T) {
	rows := []CheckedLocation{{IssueID: "rent", Version: "lease", Reference: "Clause 5", Passed: true}, {IssueID: "rent", Version: "annex", Reference: "row 4", Passed: true}}
	c := RevisionCheck{Files: []CheckedFile{{Before: "lease", After: "new", Editor: "writer", Differences: []string{"p1", "p2"}}, {Before: "annex", After: "new-annex", Editor: "writer"}}, Required: rows}
	report := CheckReport{Rendered: true, Locations: rows, Changes: []ChangeLink{{File: "new", Paragraph: "p1", IssueID: "rent"}, {File: "new", Paragraph: "p2", IssueID: "rent"}}}
	if c.Verify("writer", report) || !c.Verify("reader", report) {
		t.Fatal("independence")
	}
	report.Changes = report.Changes[:1]
	if c.Verify("reader", report) {
		t.Fatal("unapproved deadline")
	}
	report.Changes = append(report.Changes, ChangeLink{File: "new", Paragraph: "p2", IssueID: "rent"})
	report.Locations = rows[:1]
	if c.Verify("reader", report) {
		t.Fatal("annex omitted")
	}
	report.Locations = append([]CheckedLocation(nil), rows...)
	report.Locations[1].Passed = false
	if c.Verify("reader", report) {
		t.Fatal("annex unchanged")
	}
}

func TestKeepAndUncertainRevisionImpact(t *testing.T) {
	clause := CheckedLocation{IssueID: "rent", Version: "lease", Reference: "Clause 5", Passed: true}
	annex := CheckedLocation{IssueID: "rent", Version: "annex", Reference: "row 4", Passed: true}
	check := RevisionCheck{Required: []CheckedLocation{clause, annex}, Files: []CheckedFile{{Before: "lease", After: "lease", Editor: "author"}, {Before: "annex", After: "annex", Editor: "author"}}}
	report := CheckReport{Rendered: true, Locations: []CheckedLocation{clause, annex}}
	if !check.Verify("checker", report) {
		t.Fatal("KEEP should need a direct check without a fabricated edit")
	}
	changed := check.Clone()
	changed.Files[1].After = "renumbered"
	changed.Files[1].Differences = []string{"sheet#5"}
	changed.Required[1].Reference = "row 5"
	if changed.Verify("checker", report) {
		t.Fatal("prior verification survived uncertain numbering")
	}
	report.Locations = []CheckedLocation{changed.Required[1]}
	report.Changes = []ChangeLink{{File: "renumbered", Paragraph: "sheet#5", IssueID: "rent"}}
	if changed.Verify("checker", report) {
		t.Fatal("accepted partial recheck")
	}
	report.Locations = []CheckedLocation{clause, changed.Required[1]}
	if !changed.Verify("checker", report) || check.Required[1] != annex || check.Files[1].After != "annex" {
		t.Fatal("full recheck or historical pin failed")
	}
}
