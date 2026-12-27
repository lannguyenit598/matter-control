package postgres

import (
	"context"
	"encoding/json"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
)

func (t *pgMatterTx) appendCheck(ctx context.Context, r matter.AssignmentRevision) error {
	d := r.Check
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if err = t.q.AddContractRevisionCheck(ctx, mcsqlc.AddContractRevisionCheckParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, DecisionRevision: d.DecisionRevision, Details: raw}); err != nil {
		return mapMatterError(err)
	}
	for _, v := range d.Files {
		if err = t.q.LinkContractRevisionCheckFile(ctx, mcsqlc.LinkContractRevisionCheckFileParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, VersionID: v.After, BeforeID: v.Before, Editor: v.Editor, Digest: v.Hash}); err != nil {
			return mapMatterError(err)
		}
	}
	return nil
}
func loadCheck(ctx context.Context, q *mcsqlc.Queries, m string, rows []matter.AssignmentRevision) error {
	index := map[revisionKey]*matter.AssignmentRevision{}
	for i := range rows {
		r := &rows[i]
		switch r.Operation {
		case "inspect", "verify":
			index[revisionKey{r.ID, r.Revision}] = r
		}
	}
	if len(index) == 0 {
		return nil
	}
	records, err := q.ListContractRevisionCheckRows(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range records {
		key := revisionKey{v.AssignmentID, v.Revision}
		r := index[key]
		if r == nil {
			return errIssueData
		}
		if err := json.Unmarshal(v.Details, &r.Check); err != nil {
			return err
		}
		delete(index, key)
	}
	if len(index) > 0 {
		return errIssueData
	}
	return nil
}
