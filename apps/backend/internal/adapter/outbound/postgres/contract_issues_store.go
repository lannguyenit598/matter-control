package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
)

type revisionKey struct {
	id       string
	revision int64
}

func loadIssues(ctx context.Context, q *mcsqlc.Queries, m string, rows []matter.AssignmentRevision) error {
	index := map[revisionKey]*matter.AssignmentRevision{}
	for i := range rows {
		r := &rows[i]
		switch r.Operation {
		case "issue", "confirm-source", "answer":
			index[revisionKey{r.ID, r.Revision}] = r
		}
	}
	if len(index) == 0 {
		return nil
	}
	records, err := q.AllIssueRevisions(ctx, m)
	if err != nil {
		return mapMatterError(err)
	}
	for _, v := range records {
		row := index[revisionKey{v.AssignmentID, v.Revision}]
		if row == nil {
			return errIssueData
		}
		issue := &row.Issue
		if err := json.Unmarshal(v.Proposal, issue); err != nil {
			return err
		}
		issue.ID = v.IssueID
		issue.Class = v.Classification
		issue.Number = v.DisplayNumber
		issue.Revision = v.Revision
		issue.BriefRevision = v.BriefRevision
		if v.DependsOn.Valid {
			issue.DependsOn = v.DependsOn.String()
		}
		if err := json.Unmarshal(v.Authority, &issue.Source); err != nil {
			return err
		}
		if err := json.Unmarshal(v.Escalation, &issue.Escalation); err != nil {
			return err
		}
		if err := json.Unmarshal(v.Locations, &issue.Locations); err != nil {
			return err
		}
		delete(index, revisionKey{v.AssignmentID, v.Revision})
	}
	if len(index) != 0 {
		return errIssueData
	}
	return nil
}

var errIssueData = errors.New("inconsistent assignment issue revisions")

func (t *pgMatterTx) appendIssue(ctx context.Context, r matter.AssignmentRevision) error {
	m, a, n := r.MatterID, r.ID, r.Revision
	i := r.Issue
	if err := t.q.EnsureIssueIdentity(ctx, mcsqlc.EnsureIssueIdentityParams{MatterID: m, AssignmentID: a, IssueID: i.ID}); err != nil {
		return mapMatterError(err)
	}
	proposal := i
	proposal.Locations = nil
	proposal.Source = matter.IssueSource{}
	proposal.Escalation = matter.IssueQuestion{}
	raw, err := json.Marshal(proposal)
	if err != nil {
		return err
	}
	if err = t.q.AddIssueRevision(ctx, mcsqlc.AddIssueRevisionParams{MatterID: m, AssignmentID: a, Revision: n, IssueID: i.ID, BriefRevision: i.BriefRevision, DependsOn: uuidString(i.DependsOn), DisplayNumber: i.Number, Classification: i.Class, Proposal: raw}); err != nil {
		return mapMatterError(err)
	}
	for ordinal, l := range i.Locations {
		if err = t.q.AddIssueLocation(ctx, mcsqlc.AddIssueLocationParams{MatterID: m, AssignmentID: a, Revision: n, Ordinal: int32(ordinal), VersionID: uuidString(l.Version), ReferenceText: l.Reference, MissingOwner: uuidString(l.MissingOwner)}); err != nil {
			return mapMatterError(err)
		}
	}
	if i.Source.Role != "" {
		raw, err = json.Marshal(i.Source)
		if err != nil {
			return err
		}
		if err = t.q.AddIssueSource(ctx, mcsqlc.AddIssueSourceParams{MatterID: m, AssignmentID: a, Revision: n, Details: raw}); err != nil {
			return mapMatterError(err)
		}
	}
	if i.Escalation.Number != "" {
		raw, err = json.Marshal(i.Escalation)
		if err != nil {
			return err
		}
		if err = t.q.AddIssueQuestion(ctx, mcsqlc.AddIssueQuestionParams{MatterID: m, AssignmentID: a, Revision: n, Details: raw}); err != nil {
			return mapMatterError(err)
		}
	}
	return nil
}
