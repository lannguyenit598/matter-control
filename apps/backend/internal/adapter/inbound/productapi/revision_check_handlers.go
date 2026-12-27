package productapi

import "leonx.me/matter-control/internal/core/domain/matter"

type pairBody struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Editor string `json:"editor"`
}
type checkedFileBody struct {
	Before      string   `json:"before"`
	After       string   `json:"after"`
	Editor      string   `json:"editor"`
	Hash        string   `json:"hash"`
	Differences []string `json:"differences"`
	Internal    []string `json:"internal"`
	Personal    []string `json:"personal"`
	Unresolved  []string `json:"unresolved"`
	Uninspected []string `json:"uninspected"`
	Warnings    []string `json:"warnings"`
	Tracked     bool     `json:"tracked"`
	Unreadable  bool     `json:"unreadable"`
}
type locationResult struct {
	IssueID   string `json:"issueId"`
	Version   string `json:"version"`
	Reference string `json:"reference"`
	Passed    bool   `json:"passed"`
}
type linkBody struct {
	File             string `json:"file"`
	Paragraph        string `json:"paragraph"`
	IssueID          string `json:"issueId"`
	FormattingReason string `json:"formattingReason"`
}
type reportBody struct {
	Rendered        bool             `json:"rendered"`
	Locations       []locationResult `json:"locations"`
	Changes         []linkBody       `json:"changes"`
	Reason          string           `json:"reason"`
	EscalationOwner string           `json:"escalationOwner"`
	DueDate         string           `json:"dueDate"`
}

func (v reportBody) report() matter.CheckReport {
	r := matter.CheckReport{Rendered: v.Rendered, Reason: v.Reason, EscalationOwner: v.EscalationOwner, DueDate: v.DueDate}
	for _, l := range v.Locations {
		r.Locations = append(r.Locations, matter.CheckedLocation(l))
	}
	for _, change := range v.Changes {
		r.Changes = append(r.Changes, matter.ChangeLink(change))
	}
	return r
}

type checkBody struct {
	Files            []checkedFileBody `json:"files"`
	Required         []locationResult  `json:"required"`
	Report           reportBody        `json:"report"`
	Passed           bool              `json:"passed"`
	Failures         int               `json:"failures"`
	DecisionRevision int64             `json:"decisionRevision"`
}

func checkDTO(v matter.RevisionCheck) *checkBody {
	if v.DecisionRevision == 0 {
		return nil
	}
	b := checkBody{DecisionRevision: v.DecisionRevision, Files: []checkedFileBody{}, Required: []locationResult{}, Passed: v.Passed, Failures: v.Failures, Report: reportBody{Rendered: v.Report.Rendered, Reason: v.Report.Reason, EscalationOwner: v.Report.EscalationOwner, DueDate: v.Report.DueDate}}
	for _, f := range v.Files {
		b.Files = append(b.Files, checkedFileBody(f))
	}
	for _, l := range v.Required {
		b.Required = append(b.Required, locationResult(l))
	}
	for _, l := range v.Report.Locations {
		b.Report.Locations = append(b.Report.Locations, locationResult(l))
	}
	for _, l := range v.Report.Changes {
		b.Report.Changes = append(b.Report.Changes, linkBody(l))
	}
	return &b
}
