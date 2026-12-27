package postgres

import (
	"context"
	"encoding/json"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
)

func (s *pgSnapshot) ReviewByID(ctx context.Context, id string) (matter.ReviewPackage, error) {
	return reviewByID(ctx, s.q, id)
}
func (t *pgMatterTx) ReviewByID(ctx context.Context, id string) (matter.ReviewPackage, error) {
	return reviewByID(ctx, t.q, id)
}
func reviewByID(ctx context.Context, q *mcsqlc.Queries, id string) (matter.ReviewPackage, error) {
	v, err := q.GetReviewPackage(ctx, id)
	if err != nil {
		return matter.ReviewPackage{}, mapMatterError(err)
	}
	p := matter.ReviewPackage{ID: v.ID, MatterID: v.MatterID, AssignmentID: v.AssignmentID, Revision: v.Revision, WorkspaceRevision: v.WorkspaceRevision, Reviewer: v.Reviewer, ApprovalRevision: v.ApprovalRevision, Reason: v.Reason, Status: "grant", Current: v.CurrentInputs}
	err = json.Unmarshal(v.Inputs, &p.Inputs)
	return p, err
}
func loadReviews(ctx context.Context, q *mcsqlc.Queries, m string, rows []matter.AssignmentRevision) error {
	index := map[revisionKey]*matter.AssignmentRevision{}
	for i := range rows {
		r := &rows[i]
		switch r.Operation {
		case "grant", "submit", "exposed", "revoke", "compare":
			index[revisionKey{r.ID, r.Revision}] = r
		}
	}
	if len(index) == 0 {
		return nil
	}
	grants, err := q.ListReviewGrants(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range grants {
		k := revisionKey{v.AssignmentID, v.Revision}
		r := index[k]
		if r == nil {
			return errIssueData
		}
		r.Review = matter.ReviewPackage{ID: v.ID, MatterID: m, AssignmentID: v.AssignmentID, Revision: v.Revision, WorkspaceRevision: v.WorkspaceRevision, Reviewer: v.Reviewer, ApprovalRevision: v.ApprovalRevision, Reason: v.Reason, Status: "grant"}
		if err := json.Unmarshal(v.Inputs, &r.Review.Inputs); err != nil {
			return err
		}
		delete(index, k)
	}
	results, err := q.ListReviewOutcomes(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range results {
		k := revisionKey{v.AssignmentID, v.Revision}
		r := index[k]
		if r == nil {
			return errIssueData
		}
		if err := json.Unmarshal(v.Result, &r.Review); err != nil {
			return err
		}
		delete(index, k)
	}
	if len(index) > 0 {
		return errIssueData
	}
	return nil
}
func (t *pgMatterTx) appendReview(ctx context.Context, r matter.AssignmentRevision) error {
	p := r.Review
	if r.Operation == "grant" {
		raw, err := json.Marshal(p.Inputs)
		if err != nil {
			return err
		}
		if err = t.q.GrantReviewPackage(ctx, mcsqlc.GrantReviewPackageParams{ID: p.ID, MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, Reviewer: p.Reviewer, WorkspaceRevision: p.WorkspaceRevision, ApprovalRevision: p.ApprovalRevision, Inputs: raw, Reason: p.Reason}); err != nil {
			return mapMatterError(err)
		}
		for _, f := range p.Inputs.Files {
			if err = t.q.AddReviewPackageFile(ctx, mcsqlc.AddReviewPackageFileParams{MatterID: r.MatterID, AssignmentID: r.ID, PackageID: p.ID, VersionID: f.ID}); err != nil {
				return mapMatterError(err)
			}
		}
		return nil
	}
	p.Inputs = matter.ReviewInputs{}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return mapMatterError(t.q.AddReviewOutcome(ctx, mcsqlc.AddReviewOutcomeParams{MatterID: r.MatterID, AssignmentID: r.ID, Revision: r.Revision, PackageID: p.ID, Status: r.Operation, Result: raw}))
}
