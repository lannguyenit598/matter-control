package postgres

import (
	"context"
	"encoding/json"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

var _ port.AssignmentTx = (*pgMatterTx)(nil)
var _ port.AssignmentSnapshot = (*pgSnapshot)(nil)

func (s *pgSnapshot) AssignmentHistory(ctx context.Context, m matter.MatterID) ([]matter.AssignmentRevision, error) {
	return assignmentHistory(ctx, s.q, m)
}
func (t *pgMatterTx) AssignmentHistory(ctx context.Context, m matter.MatterID) ([]matter.AssignmentRevision, error) {
	return assignmentHistory(ctx, t.q, m)
}
func assignmentHistory(ctx context.Context, q *mcsqlc.Queries, m matter.MatterID) ([]matter.AssignmentRevision, error) {
	rows, err := q.ListAssignmentRevisions(ctx, m.String())
	if err != nil {
		return nil, mapMatterError(err)
	}
	out := make([]matter.AssignmentRevision, 0, len(rows))
	for _, row := range rows {
		r := matter.AssignmentRevision{ID: row.AssignmentID, SplitID: row.SplitID, IntakeID: row.IntakeID, MatterID: row.MatterID, Revision: row.Revision, Operation: row.Operation, Actor: row.ActorID, At: row.RecordedAt.UTC(),
			Plan:          matter.AssignmentPlan{Title: row.Title, Owner: row.OwnerID, DueAt: row.DueAt.UTC()},
			Appointment:   matter.Appointment{Gate: row.Gate, Delegate: row.Delegate, Reason: row.Reason, WorkspaceRevision: row.WorkspaceRevision, MembershipRevision: row.MembershipRevision},
			BriefRevision: row.BriefRevision, AppointmentRevision: row.AppointmentRevision}
		if row.Operation == "brief" {
			r.Brief.Original = row.OriginalID
			r.Brief.Main = row.MainID
			if err := json.Unmarshal(row.Facts, &r.Brief.Facts); err != nil {
				return nil, err
			}
			if err := json.Unmarshal(row.Annexes, &r.Brief.Annexes); err != nil {
				return nil, err
			}
		}
		out = append(out, r)
	}
	if err := loadIssues(ctx, q, m.String(), out); err != nil {
		return nil, err
	}
	if err := loadReviews(ctx, q, m.String(), out); err != nil {
		return nil, err
	}
	if err := loadDecisions(ctx, q, m.String(), out); err != nil {
		return nil, err
	}
	if err := loadCheck(ctx, q, m.String(), out); err != nil {
		return nil, err
	}
	if err := loadDispatch(ctx, q, m.String(), out); err != nil {
		return nil, err
	}
	return out, nil
}
func (t *pgMatterTx) InsertSplit(ctx context.Context, m, id, intake string) error {
	return mapMatterError(t.q.InsertAssignmentSplit(ctx, mcsqlc.InsertAssignmentSplitParams{ID: id, MatterID: m, IntakeID: intake}))
}
func (t *pgMatterTx) AppendAssignment(ctx context.Context, r matter.AssignmentRevision) error {
	if r.Operation == "split" {
		if err := t.q.InsertAssignmentIdentity(ctx, mcsqlc.InsertAssignmentIdentityParams{ID: r.ID, MatterID: r.MatterID, SplitID: r.SplitID}); err != nil {
			return mapMatterError(err)
		}
	}
	if err := t.q.InsertAssignmentRevision(ctx, mcsqlc.InsertAssignmentRevisionParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, Operation: r.Operation, Title: r.Plan.Title, OwnerID: r.Plan.Owner, DueAt: r.Plan.DueAt, ActorID: r.Actor, RecordedAt: r.At}); err != nil {
		return mapMatterError(err)
	}
	switch r.Operation {
	case "issue", "confirm-source", "answer":
		return t.appendIssue(ctx, r)
	case "grant", "revoke", "submit", "exposed", "compare":
		return t.appendReview(ctx, r)
	case "decide":
		return t.appendDecisions(ctx, r)
	case "inspect", "verify":
		return t.appendCheck(ctx, r)
	case "preflight", "approve-dispatch", "sent", "discrepancy":
		return t.appendDispatch(ctx, r)
	case "brief":
		facts, err := json.Marshal(r.Brief.Facts)
		if err != nil {
			return err
		}
		if err = t.q.InsertAssignmentBrief(ctx, mcsqlc.InsertAssignmentBriefParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, OriginalID: r.Brief.Original, MainID: r.Brief.Main, Facts: facts}); err != nil {
			return mapMatterError(err)
		}
		for _, id := range r.Brief.Annexes {
			if err = t.q.InsertAssignmentAnnex(ctx, mcsqlc.InsertAssignmentAnnexParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, VersionID: id}); err != nil {
				return mapMatterError(err)
			}
		}
	case "appoint":
		a := r.Appointment
		return mapMatterError(t.q.InsertAssignmentAppointment(ctx, mcsqlc.InsertAssignmentAppointmentParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, Gate: a.Gate, Delegate: uuidString(a.Delegate), Reason: a.Reason, WorkspaceRevision: a.WorkspaceRevision, MembershipRevision: a.MembershipRevision}))
	case "approve":
		return mapMatterError(t.q.InsertAssignmentApproval(ctx, mcsqlc.InsertAssignmentApprovalParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, BriefRevision: r.BriefRevision, AppointmentRevision: r.AppointmentRevision}))
	}
	return nil
}
