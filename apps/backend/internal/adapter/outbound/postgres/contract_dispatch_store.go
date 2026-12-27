package postgres

import (
	"context"
	"encoding/json"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
)

func (t *pgMatterTx) appendDispatch(ctx context.Context, r matter.AssignmentRevision) error {
	d := r.Dispatch
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if err = t.q.AddContractDispatch(ctx, mcsqlc.AddContractDispatchParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, CheckRevision: d.CheckRevision, Details: raw}); err != nil {
		return mapMatterError(err)
	}
	for i, v := range d.Files {
		if err = t.q.LinkContractDispatchFile(ctx, mcsqlc.LinkContractDispatchFileParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, VersionID: v, Digest: d.Hashes[i]}); err != nil {
			return mapMatterError(err)
		}
	}
	return nil
}
func loadDispatch(ctx context.Context, q *mcsqlc.Queries, m string, rows []matter.AssignmentRevision) error {
	index := map[revisionKey]*matter.AssignmentRevision{}
	for i := range rows {
		r := &rows[i]
		switch r.Operation {
		case "preflight", "approve-dispatch", "sent", "discrepancy":
			index[revisionKey{r.ID, r.Revision}] = r
		}
	}
	if len(index) == 0 {
		return nil
	}
	records, err := q.ListContractDispatchRows(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range records {
		key := revisionKey{v.AssignmentID, v.Revision}
		r := index[key]
		if r == nil {
			return errIssueData
		}
		if err := json.Unmarshal(v.Details, &r.Dispatch); err != nil {
			return err
		}
		delete(index, key)
	}
	if len(index) > 0 {
		return errIssueData
	}
	return nil
}
