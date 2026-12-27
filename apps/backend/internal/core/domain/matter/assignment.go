package matter

import (
	"slices"
	"strings"
	"time"
)

type AssignmentPlan struct {
	Title, Owner string
	DueAt        time.Time
}

func (p AssignmentPlan) Valid() bool {
	_, err := NewActorID(p.Owner)
	return err == nil && strings.TrimSpace(p.Title) != "" && len(p.Title) <= 300 && !p.DueAt.IsZero() && p.DueAt.Year() >= 1 && p.DueAt.Year() < 10000
}

type BriefFact struct {
	Text, Source string
	Confirmed    bool
}
type BriefQuestion struct{ Text, Impact, Respondent string }
type BriefFacts struct {
	Purpose, Side, Recipient, TierReason, Questions, ReferenceDate, Exclusions, Deliverables, CompanyPermission, NDA, SuspiciousLocation string
	Known                                                                                                                                []BriefFact
	Missing                                                                                                                              []BriefQuestion
	Neutral                                                                                                                              bool
}

func (f BriefFacts) Valid() bool {
	if _, err := time.Parse(time.DateOnly, f.ReferenceDate); err != nil || !f.Neutral || len(f.Known) == 0 || len(f.Missing) > 100 || len(f.Known) > 100 {
		return false
	}
	permissions := []string{"UNKNOWN", "YES", "NO"}
	if !slices.Contains(permissions, f.CompanyPermission) || !slices.Contains(permissions, f.NDA) {
		return false
	}
	required := []string{f.Purpose, f.Side, f.Recipient, f.TierReason, f.Questions, f.Exclusions, f.Deliverables}
	for _, k := range f.Known {
		if !k.Confirmed {
			return false
		}
		required = append(required, k.Text, k.Source)
	}
	for _, q := range f.Missing {
		required = append(required, q.Text, q.Impact, q.Respondent)
	}
	for _, s := range required {
		if strings.TrimSpace(s) == "" || len(s) > 4000 {
			return false
		}
	}
	return len(f.SuspiciousLocation) <= 1000
}

type NeutralBrief struct {
	Original, Main string
	Annexes        []string
	Facts          BriefFacts
}
type Appointment struct {
	Gate, Delegate, Reason                string
	WorkspaceRevision, MembershipRevision int64
}
type AssignmentRevision struct {
	Check                              RevisionCheck
	Dispatch                           Dispatch
	Decisions                          DecisionSet
	Review                             ReviewPackage
	Issue                              ContractIssue
	ID, SplitID, IntakeID, MatterID    string
	Revision                           int64
	Operation, Actor                   string
	At                                 time.Time
	Plan                               AssignmentPlan
	Brief                              NeutralBrief
	Appointment                        Appointment
	BriefRevision, AppointmentRevision int64
}

// Clone keeps adapter-owned facts isolated from callers.
func (r AssignmentRevision) Clone() AssignmentRevision {
	r.Check = r.Check.Clone()
	r.Dispatch = r.Dispatch.Clone()
	r.Decisions = r.Decisions.Clone()
	r.Review = r.Review.Clone()
	r.Issue.Locations = slices.Clone(r.Issue.Locations)
	r.Brief.Annexes = slices.Clone(r.Brief.Annexes)
	r.Brief.Facts.Known = slices.Clone(r.Brief.Facts.Known)
	r.Brief.Facts.Missing = slices.Clone(r.Brief.Facts.Missing)
	return r
}

type LegalAssignment struct {
	AuthorityCurrent bool
	Round            ReviewPackage
	AssignmentRevision
	History                        []AssignmentRevision
	D1, D2, CurrentBrief, Approval AssignmentRevision
	D1Approved                     bool
}

func (a *LegalAssignment) Apply(r AssignmentRevision) {
	a.AssignmentRevision = r
	a.History = append(a.History, r)
	if a.Round.Status == "grant" {
		a.Round.Current = false
	}
	switch r.Operation {
	case "grant", "revoke", "submit", "exposed", "compare":
		a.Round = r.Review
		a.Round.Current = r.Operation == "grant"
	case "plan":
		a.CurrentBrief = AssignmentRevision{}
	case "brief":
		a.CurrentBrief = r
	case "appoint":
		if r.Appointment.Gate == "D1" {
			a.D1 = r
		} else {
			a.D2 = r
		}
	case "approve":
		a.Approval = r
	}
	a.D1Approved = a.Approval.Revision > 0 && a.CurrentBrief.Revision == a.Approval.BriefRevision && a.D1.Revision == a.Approval.AppointmentRevision
}
