package matter

import "slices"

type FilePair struct{ Before, After, Editor string }
type CheckedFile struct {
	Before, After, Editor, Hash                                        string
	Differences, Internal, Personal, Unresolved, Uninspected, Warnings []string
	Tracked, Unreadable                                                bool
}
type CheckedLocation struct {
	IssueID, Version, Reference string
	Passed                      bool
}
type ChangeLink struct{ File, Paragraph, IssueID, FormattingReason string }
type CheckReport struct {
	Rendered                         bool
	Locations                        []CheckedLocation
	Changes                          []ChangeLink
	Reason, EscalationOwner, DueDate string
}
type RevisionCheck struct {
	DecisionRevision int64
	Files            []CheckedFile
	Required         []CheckedLocation
	Report           CheckReport
	Checker          Appointment
	Passed           bool
	Failures         int
}

func (c RevisionCheck) Clone() RevisionCheck {
	c.Required = slices.Clone(c.Required)
	c.Report.Changes = slices.Clone(c.Report.Changes)
	c.Report.Locations = slices.Clone(c.Report.Locations)
	c.Files = slices.Clone(c.Files)
	for n := range c.Files {
		f := &c.Files[n]
		f.Differences = slices.Clone(f.Differences)
		f.Internal = slices.Clone(f.Internal)
		f.Personal = slices.Clone(f.Personal)
		f.Unresolved = slices.Clone(f.Unresolved)
		f.Uninspected = slices.Clone(f.Uninspected)
		f.Warnings = slices.Clone(f.Warnings)
	}
	return c
}
func (c RevisionCheck) Verify(actor string, r CheckReport) bool {
	if actor == "" || !r.Rendered || len(c.Files) == 0 || len(c.Required) != len(r.Locations) {
		return false
	}
	expected := map[[2]string]bool{}
	linked := map[[2]string]bool{}
	for _, f := range c.Files {
		if f.Editor == actor || f.Editor == "" || f.Unreadable {
			return false
		}
		for _, p := range f.Differences {
			expected[[2]string{f.After, p}] = true
		}
		for _, l := range c.Required {
			if l.Version == f.Before {
				linked[[2]string{f.After, l.IssueID}] = true
			}
		}
	}
	for n, l := range c.Required {
		l.Passed = true
		if r.Locations[n] != l {
			return false
		}
	}
	for _, change := range r.Changes {
		key := [2]string{change.File, change.Paragraph}
		if !expected[key] {
			return false
		}
		delete(expected, key)
		if change.IssueID == "" {
			if !present(change.FormattingReason) {
				return false
			}
		} else if !linked[[2]string{change.File, change.IssueID}] || change.FormattingReason != "" {
			return false
		}
	}
	return len(expected) == 0
}
