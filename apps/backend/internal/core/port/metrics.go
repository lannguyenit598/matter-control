package port

import (
	"context"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
)

// ---------- Workspace NSM metrics (MC-ZCODE-METRICS-20261117, read-only) ----------

// WorkspaceMetricsQuery reads the derived NSM counters for one workspace over a
// half-open (from, until] window in UTC.
type WorkspaceMetricsQuery struct {
	ActorID     string
	WorkspaceID string
	From        time.Time
	Until       time.Time
}

// WorkspaceMetricsSnapshot reads the counters inside a store view. The postgres adapter joins
// through matters.workspace_id; the counters touch only tables existing product reads already
// cover, so no new grant class is introduced.
type WorkspaceMetricsSnapshot interface {
	WorkspaceMetrics(ctx context.Context, w matter.WorkspaceID, from, until time.Time) (matter.WorkspaceMetrics, error)
}

// MetricsService defines the metrics use case.
type MetricsService interface {
	WorkspaceMetrics(ctx context.Context, q WorkspaceMetricsQuery) (matter.WorkspaceMetrics, error)
}
