package matter

import (
	"slices"
	"strings"
	"time"
)

type IssueLocation struct{ Version, Reference, MissingOwner string }
type IssueSource struct {
	Role, Level, Citation, Provision, Access, AccessDate, Applicability, Transition, Confidence string
	ConfirmedBy, ConfirmedAt                                                                    string
}
type IssueQuestion struct{ Number, Kind, Text, Recipient, DueDate, Impact, Answer, AnsweredBy, AnsweredAt string }
type ContractIssue struct {
	ID, Number, Class, Cluster, Step, Evidence, Consequence, Treatment, Question, DependsOn string
	Desired, Minimum, Alternative, CommercialReason                                         string
	Substantive                                                                             bool
	Locations                                                                               []IssueLocation
	Source                                                                                  IssueSource
	Escalation                                                                              IssueQuestion
	BriefRevision, Revision                                                                 int64
}

func present(values ...string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "" || len(v) > 4000 {
			return false
		}
	}
	return true
}
func validDate(s string) bool { _, err := time.Parse(time.DateOnly, s); return err == nil }
func (i ContractIssue) Valid(others []ContractIssue) bool {
	if !present(i.ID, i.Number, i.Cluster, i.Step, i.Evidence, i.Consequence, i.Treatment, i.Question) || len(i.Locations) == 0 || len(i.Locations) > 100 {
		return false
	}
	switch i.Class {
	case "A":
		if !present(i.Desired, i.Minimum, i.Alternative) {
			return false
		}
	case "B":
	case "C":
		if i.Substantive {
			return false
		}
	default:
		return false
	}
	for _, l := range i.Locations {
		if !present(l.Reference) || (l.Version == "") == (l.MissingOwner == "") {
			return false
		}
	}
	s := i.Source
	if s.Role == "" {
		if !present(i.CommercialReason) || s != (IssueSource{}) {
			return false
		}
	} else {
		if !slices.Contains([]string{"PRIMARY", "SUPPORTING"}, s.Role) || !slices.Contains([]string{"S0", "S1", "S2"}, s.Level) || !present(s.Citation) || i.CommercialReason != "" {
			return false
		}
		if s.Level != "S0" && (!present(s.Provision, s.Access, s.Applicability, s.Transition, s.Confidence) || !validDate(s.AccessDate)) {
			return false
		}
		if s.Level == "S2" && !present(s.ConfirmedBy, s.ConfirmedAt) {
			return false
		}
	}
	q := i.Escalation
	if q != (IssueQuestion{}) && (!present(q.Number, q.Text, q.Recipient, q.Impact) || !validDate(q.DueDate) || (q.Kind != "FACT" && q.Kind != "MANAGEMENT")) {
		return false
	}
	links := map[string]string{}
	for _, v := range others {
		if v.ID != i.ID && v.Number == i.Number {
			return false
		}
		links[v.ID] = v.DependsOn
	}
	seen := map[string]bool{i.ID: true}
	for dep := i.DependsOn; dep != ""; {
		next, ok := links[dep]
		if !ok || seen[dep] {
			return false
		}
		seen[dep] = true
		dep = next
	}
	return true
}
func (i ContractIssue) Blocked() bool {
	for _, l := range i.Locations {
		if l.MissingOwner != "" {
			return true
		}
	}
	if i.Escalation.Number != "" && strings.TrimSpace(i.Escalation.Answer) == "" {
		return true
	}
	s := i.Source
	if s.Role == "" {
		return !present(i.CommercialReason)
	}
	return s.Level == "S0" || i.Class == "A" && (s.Level != "S2" || !present(s.ConfirmedBy, s.ConfirmedAt))
}
func SuggestClassification(issues []ContractIssue) bool {
	n := 0
	for _, i := range issues {
		if i.Class == "A" {
			n++
		}
	}
	return len(issues) >= 5 && n*5 >= len(issues)*2
}
func (a LegalAssignment) Issues() []ContractIssue {
	rows := []ContractIssue{}
	indices := map[string]int{}
	for _, r := range a.History {
		if r.Issue.ID == "" {
			continue
		}
		i, ok := indices[r.Issue.ID]
		if !ok {
			i = len(rows)
			indices[r.Issue.ID] = i
			rows = append(rows, ContractIssue{})
		}
		rows[i] = r.Issue
	}
	return rows
}
func (a LegalAssignment) IssueBlocked(i ContractIssue) bool {
	issues := a.Issues()
	for steps := 0; steps <= len(issues); steps++ {
		if !a.D1Approved || i.BriefRevision != a.CurrentBrief.Revision || i.Blocked() {
			return true
		}
		if i.DependsOn == "" {
			return false
		}
		index := slices.IndexFunc(issues, func(x ContractIssue) bool { return x.ID == i.DependsOn })
		if index < 0 {
			return true
		}
		i = issues[index]
	}
	return true
}
