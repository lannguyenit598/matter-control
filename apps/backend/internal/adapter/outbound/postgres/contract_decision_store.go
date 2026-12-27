package postgres

import (
	"context"
	"encoding/json"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
)

func (t *pgMatterTx) appendDecisions(ctx context.Context, r matter.AssignmentRevision) error {
	d := r.Decisions
	if err := t.q.AddDecisionSet(ctx, mcsqlc.AddDecisionSetParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, PackageID: d.PackageID, AppointmentRevision: d.AppointmentRevision, ApprovalRevision: d.ApprovalRevision}); err != nil {
		return mapMatterError(err)
	}
	for n, v := range d.Rows {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if err = t.q.AddDecision(ctx, mcsqlc.AddDecisionParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, IssueID: v.IssueID, IssueRevision: v.IssueRevision, Ordinal: int32(n), Choice: v.Choice, Terms: raw}); err != nil {
			return mapMatterError(err)
		}
	}
	return nil
}
func loadDecisions(ctx context.Context, q *mcsqlc.Queries, m string, rows []matter.AssignmentRevision) error {
	index := map[revisionKey]*matter.AssignmentRevision{}
	for i := range rows {
		r := &rows[i]
		if r.Operation == "decide" {
			index[revisionKey{r.ID, r.Revision}] = r
		}
	}
	if len(index) == 0 {
		return nil
	}
	list, err := q.ListDecisions(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range list {
		r := index[revisionKey{v.AssignmentID, v.Revision}]
		if r == nil {
			return errIssueData
		}
		d := &r.Decisions
		d.PackageID = v.PackageID
		d.AppointmentRevision = v.AppointmentRevision
		d.ApprovalRevision = v.ApprovalRevision
		var choice matter.Decision
		if err := json.Unmarshal(v.Terms, &choice); err != nil {
			return err
		}
		d.Rows = append(d.Rows, choice)
	}
	for _, r := range index {
		if len(r.Decisions.Rows) == 0 {
			return errIssueData
		}
	}
	return nil
}
