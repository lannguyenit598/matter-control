package matter

import (
	"net/mail"
	"slices"
	"strings"
	"time"
)

type Dispatch struct {
	CheckRevision, ApprovalRevision                                       int64
	Recipients, Files, Hashes                                             []string
	Purpose, Summary, Reason, Channel                                     string
	Names, Annexes, Visual, PersonalReviewed, Manual, EligibleForApproval bool
	Approver                                                              Appointment
	SentAt                                                                time.Time
}

func (d Dispatch) Clone() Dispatch {
	d.Files = slices.Clone(d.Files)
	d.Recipients = slices.Clone(d.Recipients)
	d.Hashes = slices.Clone(d.Hashes)
	return d
}
func (d Dispatch) SameEnvelope(other Dispatch) bool {
	return d.Purpose == other.Purpose && slices.Equal(d.Files, other.Files) && slices.Equal(d.Recipients, other.Recipients)
}
func (d Dispatch) ValidEnvelope() bool {
	if !present(d.Purpose) || len(d.Recipients) == 0 || len(d.Files) == 0 {
		return false
	}
	used := map[string]bool{}
	for _, who := range d.Recipients {
		addr, err := mail.ParseAddress(who)
		if err != nil || addr.Address != who || used[who] {
			return false
		}
		used[who] = true
	}
	return true
}
func (d Dispatch) Eligible(files []CheckedFile) bool {
	if !d.ValidEnvelope() || !present(d.Summary) || !d.Names || !d.Annexes || !d.Visual || len(d.Files) != len(files) {
		return false
	}
	for n, f := range files {
		if f.Hash == "" || f.After != d.Files[n] || f.Unreadable || len(f.Internal)+len(f.Unresolved) > 0 {
			return false
		}
		if len(f.Personal) > 0 && !d.PersonalReviewed || len(f.Uninspected) > 0 && !d.Manual {
			return false
		}
		if len(f.Warnings) > 0 && !strings.EqualFold(d.Purpose, "Negotiation") {
			return false
		}
	}
	return true
}

func (a LegalAssignment) RiskSummary(note string) string {
	lines := []string{}
	decisions := a.CurrentDecisions()
	for _, i := range a.Issues() {
		d, ok := decisions[i.ID]
		if !ok || d.Choice == "REJECT" || (i.Class != "A" && i.Class != "B") {
			continue
		}
		parts := []string{i.Number, i.Class, i.Question, d.Choice, d.Terms, d.Reason}
		if i.Escalation.Number != "" && i.Escalation.Answer == "" {
			parts = append(parts, i.Escalation.Number, i.Escalation.Text, i.Escalation.DueDate)
		}
		lines = append(lines, strings.Join(parts, " · "))
	}
	return strings.Join(append(lines, note), "\n")
}
