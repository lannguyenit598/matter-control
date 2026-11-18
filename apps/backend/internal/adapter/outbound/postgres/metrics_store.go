package postgres

// MC-ZCODE-METRICS-20261117 adapter: the workspace NSM counters, read inside the store view.
// Every query joins through matters.workspace_id and touches only tables with existing
// mc_runtime SELECT grants — no new grant class, no new table.

import (
	"context"
	"time"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

var _ port.WorkspaceMetricsSnapshot = (*pgSnapshot)(nil)

// WorkspaceMetrics aggregates the window's derived counters over the workspace's matters.
func (s *pgSnapshot) WorkspaceMetrics(ctx context.Context, w matter.WorkspaceID, from, until time.Time) (matter.WorkspaceMetrics, error) {
	out := matter.WorkspaceMetrics{From: from.UTC(), Until: until.UTC()}

	verified, err := s.q.CountVerifiedAssessmentsOfWorkspace(ctx, mcsqlc.CountVerifiedAssessmentsOfWorkspaceParams{
		WorkspaceID: w.String(), FromTs: from.UTC(), UntilTs: until.UTC(),
	})
	if err != nil {
		return out, mapMatterError(err)
	}
	out.VerifiedCriteria = verified

	completed, err := s.q.CountActionsCompletedOfWorkspace(ctx, mcsqlc.CountActionsCompletedOfWorkspaceParams{
		WorkspaceID: w.String(), FromTs: from.UTC(), UntilTs: until.UTC(),
	})
	if err != nil {
		return out, mapMatterError(err)
	}
	out.ActionsCompleted = completed

	reqVerified, err := s.q.CountRequirementsVerifiedOfWorkspace(ctx, w.String())
	if err != nil {
		return out, mapMatterError(err)
	}
	out.RequirementsVerified = reqVerified

	turn, err := s.q.ReviewTurnaroundOfWorkspace(ctx, mcsqlc.ReviewTurnaroundOfWorkspaceParams{
		WorkspaceID: w.String(), FromTs: from.UTC(), UntilTs: until.UTC(),
	})
	if err != nil {
		return out, mapMatterError(err)
	}
	out.ReviewTurnaroundP50Secs = turn.P50Secs
	out.ReviewTurnaroundP90Secs = turn.P90Secs

	outcomes, err := s.q.CountFilingOutcomesOfWorkspace(ctx, mcsqlc.CountFilingOutcomesOfWorkspaceParams{
		WorkspaceID: w.String(), FromTs: from.UTC(), UntilTs: until.UTC(),
	})
	if err != nil {
		return out, mapMatterError(err)
	}
	out.FilingOutcomes = outcomes

	kinds, err := s.q.WorkspaceEventActivity(ctx, mcsqlc.WorkspaceEventActivityParams{
		WorkspaceID: w.String(), FromTs: from.UTC(), UntilTs: until.UTC(),
	})
	if err != nil {
		return out, mapMatterError(err)
	}
	out.EventActivity = make([]matter.EventKindCount, 0, len(kinds))
	for _, k := range kinds {
		out.EventActivity = append(out.EventActivity, matter.EventKindCount{Kind: k.Kind, Count: k.N})
	}
	return out, nil
}
