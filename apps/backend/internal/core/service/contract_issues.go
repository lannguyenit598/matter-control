package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

func requireD1(ctx context.Context, env *workEnv, a matter.LegalAssignment) error {
	current, err := appointmentCurrent(ctx, env.tx, env.header, a.D1.Appointment)
	if err != nil {
		return err
	}
	if !current || !a.D1Approved {
		return rejected("d1-required", "the current brief needs an authorized D1 approval")
	}
	return nil
}
func prepareIssue(ctx context.Context, env *workEnv, c port.AssignmentCmd, a matter.LegalAssignment, row *matter.AssignmentRevision) error {
	if err := requireD1(ctx, env, a); err != nil {
		return err
	}
	issues := a.Issues()
	index := slices.IndexFunc(issues, func(x matter.ContractIssue) bool { return x.ID == c.IssueID })
	if index < 0 && (c.IssueID != "" || c.Operation != "issue") {
		return port.ErrNotFound
	}
	var current matter.ContractIssue
	if index >= 0 {
		current = issues[index]
	}
	b := a.CurrentBrief
	now := env.tCmd.UTC().Format(time.RFC3339Nano)
	if c.Operation != "issue" && current.BriefRevision != b.Revision {
		return rejected("stale-issue", "review the changed brief before confirming this issue")
	}
	i := current
	switch c.Operation {
	case "issue":
		i = c.Issue
		i.ID = current.ID
		if i.ID == "" {
			i.ID = env.ids.NewRecordID()
		}
		if i.Source.Level == "S2" || i.Source.ConfirmedBy != "" || i.Escalation.Answer != "" {
			return rejected("invalid-attribution", "confirm or answer personally in a separate command")
		}
		if current.Escalation.Number != "" && current.Escalation.Answer == "" && current.Escalation.Number != i.Escalation.Number {
			return rejected("question-pending", "answer the pending question before replacing it")
		}
		for _, l := range i.Locations {
			if l.MissingOwner != "" {
				_, ok, err := assignmentMember(ctx, env.tx, env.header, l.MissingOwner)
				if err != nil {
					return err
				}
				if !ok {
					return rejected("missing-owner", "identify an active owner of the missing input")
				}
			} else if l.Version != b.Brief.Main && !slices.Contains(b.Brief.Annexes, l.Version) {
				return rejected("unknown-location", "choose a pinned main document or annex")
			}
		}
	case "confirm-source":
		if i.Source.Level != "S1" {
			return rejected("source-not-examined", "examine the text before confirming it")
		}
		i.Source.Level = "S2"
		i.Source.ConfirmedBy = env.actor.String()
		i.Source.ConfirmedAt = now
	case "answer":
		if i.Escalation.Number == "" || i.Escalation.Answer != "" || strings.TrimSpace(c.Answer) == "" || len(c.Answer) > 4000 {
			return rejected("invalid-answer", "answer one open question")
		}
		i.Escalation.Answer = c.Answer
		i.Escalation.AnsweredBy = env.actor.String()
		i.Escalation.AnsweredAt = now
	}
	i.BriefRevision = b.Revision
	i.Revision = row.Revision
	if !i.Valid(issues) {
		return rejected("invalid-issue", "check classification, alternatives, dependencies, source and unanswered question")
	}
	row.Issue = i
	return nil
}
