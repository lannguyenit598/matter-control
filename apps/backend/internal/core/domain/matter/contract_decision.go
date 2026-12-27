package matter

import "slices"

type Decision struct {
	IssueID, Choice, Terms, Reason, Alternatives, Conditions string
	IssueRevision                                            int64
	Locations                                                []string
}
type DecisionSet struct {
	PackageID                             string
	AppointmentRevision, ApprovalRevision int64
	Rows                                  []Decision
}

func (d DecisionSet) Clone() DecisionSet {
	d.Rows = slices.Clone(d.Rows)
	for i := range d.Rows {
		d.Rows[i].Locations = slices.Clone(d.Rows[i].Locations)
	}
	return d
}
func (a LegalAssignment) ValidDecisions(rows []Decision) bool {
	issues := a.Issues()
	if len(rows) == 0 || len(rows) != len(issues) {
		return false
	}
	open := map[string]ContractIssue{}
	for _, i := range issues {
		open[i.ID] = i
	}
	resolved := map[string]bool{}
	terms := map[[2]string]string{}
	selected := false
	for _, d := range rows {
		i, ok := open[d.IssueID]
		if !ok || i.Revision != d.IssueRevision || !present(d.Reason) {
			return false
		}
		delete(open, d.IssueID)
		if d.Choice == "DEFER" {
			continue
		}
		selected = true
		if i.BriefRevision != a.CurrentBrief.Revision {
			return false
		}
		if d.Choice == "ESCALATE" {
			if i.Escalation.Number == "" || i.Escalation.Answer != "" {
				return false
			}
			continue
		}
		if i.DependsOn != "" && !resolved[i.DependsOn] {
			return false
		}
		if d.Choice == "REJECT" {
			resolved[i.ID] = true
			continue
		}
		if !slices.Contains([]string{"KEEP", "REVISE", "ADD", "REMOVE"}, d.Choice) || !present(d.Terms, d.Alternatives, d.Conditions) || len(d.Locations) != len(i.Locations) {
			return false
		}
		if i.Escalation.Kind == "FACT" && i.Escalation.Answer == "" {
			return false
		}
		for n, l := range i.Locations {
			if l.MissingOwner != "" || l.Reference != d.Locations[n] {
				return false
			}
			key := [2]string{l.Version, l.Reference}
			if prior, ok := terms[key]; ok && prior != d.Terms {
				return false
			}
			terms[key] = d.Terms
		}
		resolved[i.ID] = !i.Blocked()
	}
	return selected && len(open) == 0
}
func (a LegalAssignment) CurrentDecisions() map[string]Decision {
	current := map[string]Decision{}
	for _, r := range a.History {
		if r.Issue.ID != "" {
			delete(current, r.Issue.ID)
		}
		set := r.Decisions
		if set.PackageID != a.Round.ID || set.AppointmentRevision != a.D2.Revision || set.ApprovalRevision != a.Approval.Revision {
			continue
		}
		for _, d := range set.Rows {
			if d.Choice == "DEFER" {
				delete(current, d.IssueID)
			} else {
				current[d.IssueID] = d
			}
		}
	}
	return current
}
