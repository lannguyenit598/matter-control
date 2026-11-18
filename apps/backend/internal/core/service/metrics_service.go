package service

// MC-ZCODE-METRICS-20261117: the workspace NSM read service. One workspace-scoped, read-only
// aggregation over rows the product already owns — no new state, no new grant class, no
// judgement. Authorization mirrors the playbook read: any ACTIVE workspace member; everyone
// else is uniformly hidden.

import (
	"context"
	"fmt"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/policy"
	"leonx.me/matter-control/internal/core/port"
)

// Metrics is the NSM read service on the shared store.
type Metrics struct {
	store port.MatterStore
}

// NewMetricsService builds the read service over the workspace store.
func NewMetricsService(store port.MatterStore) *Metrics {
	return &Metrics{store: store}
}

// WorkspaceMetrics returns the derived counters over the half-open (from, until] window. The
// window is explicit (the house reports-deterministically rule: scope and time are always
// named, never defaulted behind the caller's back).
func (s *Metrics) WorkspaceMetrics(ctx context.Context, q port.WorkspaceMetricsQuery) (matter.WorkspaceMetrics, error) {
	wsID, err := matter.NewWorkspaceID(q.WorkspaceID)
	if err != nil {
		return matter.WorkspaceMetrics{}, err
	}
	actor, err := matter.NewActorID(q.ActorID)
	if err != nil {
		return matter.WorkspaceMetrics{}, err
	}
	if !q.Until.After(q.From) {
		return matter.WorkspaceMetrics{}, rejected("invalid-window", "the window must satisfy from < until")
	}
	var out matter.WorkspaceMetrics
	err = s.store.View(ctx, func(snap port.MatterSnapshot) error {
		if _, err := snap.WorkspaceByID(ctx, wsID); err != nil {
			return port.ErrNotFound
		}
		ws, wsErr := snap.WorkspaceMembership(ctx, wsID, actor)
		wa := policy.WorkspaceAccess{}
		if wsErr == nil && ws.Status == matter.StatusActive {
			wa.WorkspaceFound, wa.WorkspaceRole = true, ws.Role
		}
		if d := policy.DecideWorkspaceRead(wa); !d.Allowed {
			return port.ErrNotFound
		}
		ms, ok := snap.(port.WorkspaceMetricsSnapshot)
		if !ok {
			return fmt.Errorf("matter snapshot does not support workspace metrics")
		}
		out, err = ms.WorkspaceMetrics(ctx, wsID, q.From.UTC(), q.Until.UTC())
		return err
	})
	return out, err
}
