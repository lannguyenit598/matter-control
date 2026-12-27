package service

import (
	"context"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

func requireD2(ctx context.Context, env *workEnv, a matter.LegalAssignment) error {
	if err := requireD1(ctx, env, a); err != nil {
		return err
	}
	if a.Round.Status != "compare" || a.Round.ApprovalRevision != a.Approval.Revision {
		return rejected("comparison-required", "compare the current independent assessment")
	}
	ok, err := appointmentCurrent(ctx, env.tx, env.header, a.D2.Appointment)
	if err != nil {
		return err
	}
	if !ok {
		return port.ErrForbidden
	}
	return nil
}
func prepareDecisions(ctx context.Context, env *workEnv, c port.AssignmentCmd, a matter.LegalAssignment, r *matter.AssignmentRevision) error {
	if err := requireD2(ctx, env, a); err != nil {
		return err
	}
	if a.D2.Appointment.Delegate != env.actor.String() {
		return port.ErrForbidden
	}
	if !a.ValidDecisions(c.Decisions) {
		return rejected("invalid-batch", "check prerequisites, all locations, issue revisions, terms and exclusions")
	}
	compared := map[string]bool{}
	for _, v := range a.Round.Comparisons {
		compared[v.IssueID] = true
	}
	for _, v := range c.Decisions {
		if !compared[v.IssueID] && v.Choice != "DEFER" {
			return rejected("unreviewed-issue", "compare this issue before deciding")
		}
	}
	r.Decisions = matter.DecisionSet{PackageID: a.Round.ID, AppointmentRevision: a.D2.Revision, ApprovalRevision: a.Approval.Revision, Rows: c.Decisions}
	return nil
}
