package mattercontrol

// MC-ZCODE-METRICS-20261117 memory double: workspace NSM counters computed from the same
// in-memory rows the contract harness already drives, so the authorization and the read shape
// are exercised end-to-end (the postgres adapter carries the exact SQL).

import (
	"context"
	"sort"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

var _ port.WorkspaceMetricsSnapshot = (*memSnapshot)(nil)

// workspaceMatterIDs lists the workspace's matters in this snapshot.
func (s *memSnapshot) workspaceMatterIDs(w matter.WorkspaceID) map[matter.MatterID]bool {
	out := make(map[matter.MatterID]bool)
	for id, h := range s.state.matters {
		if h.WorkspaceID == w {
			out[id] = true
		}
	}
	return out
}

func (s *memSnapshot) WorkspaceMetrics(_ context.Context, w matter.WorkspaceID, from, until time.Time) (matter.WorkspaceMetrics, error) {
	out := matter.WorkspaceMetrics{From: from.UTC(), Until: until.UTC()}
	matters := s.workspaceMatterIDs(w)

	for _, a := range s.state.assessments {
		if !matters[a.MatterID] || a.Verdict != matter.VerdictAccepted || a.RevokedAt != nil {
			continue
		}
		if a.RecordedAt.After(from) && !a.RecordedAt.After(until) {
			out.VerifiedCriteria++
			if c, ok := s.state.claims[a.ClaimID]; ok {
				secs := a.RecordedAt.Sub(c.ClaimedAt).Seconds()
				if secs < 0 {
					secs = 0
				}
				out.ReviewTurnaroundP50Secs += secs
				out.ReviewTurnaroundP90Secs += secs
			}
		}
	}
	if out.VerifiedCriteria > 0 {
		// The memory double approximates the postgres percentiles with the mean; the exact
		// percentile SQL is pinned by the postgres tests, not by the contract harness.
		out.ReviewTurnaroundP50Secs /= float64(out.VerifiedCriteria)
		out.ReviewTurnaroundP90Secs /= float64(out.VerifiedCriteria)
	}

	for _, item := range s.state.actions {
		if !matters[item.MatterID] || item.CompletedAt == nil {
			continue
		}
		if item.CompletedAt.After(from) && !item.CompletedAt.After(until) {
			out.ActionsCompleted++
		}
	}
	for _, item := range s.state.requirements {
		if matters[item.MatterID] && item.Verification == matter.VerificationVerified {
			out.RequirementsVerified++
		}
	}

	for _, o := range s.state.filingObs {
		if !matters[o.MatterID] {
			continue
		}
		if (o.Kind == matter.ObsNegative || o.Kind == matter.ObsCloseNegative) &&
			o.ObservedAt.After(from) && !o.ObservedAt.After(until) {
			out.FilingOutcomes++
		}
	}

	counts := map[string]int64{}
	for _, r := range s.state.records {
		if !matters[r.MatterID] || !r.RecordedAt.After(from) || r.RecordedAt.After(until) {
			continue
		}
		counts[r.Type]++
	}
	for kind, n := range counts {
		out.EventActivity = append(out.EventActivity, matter.EventKindCount{Kind: kind, Count: n})
	}
	sort.Slice(out.EventActivity, func(i, j int) bool {
		if out.EventActivity[i].Count != out.EventActivity[j].Count {
			return out.EventActivity[i].Count > out.EventActivity[j].Count
		}
		return out.EventActivity[i].Kind < out.EventActivity[j].Kind
	})
	if len(out.EventActivity) > 10 {
		out.EventActivity = out.EventActivity[:10]
	}
	return out, nil
}
