package productapi

// MC-ZCODE-METRICS-20261117 HTTP surface: the workspace NSM counters, a bounded read-only
// aggregation for pilot measurement. The window is explicit (from < until, RFC 3339, UTC) —
// the house reports deterministically from named scope and time, never from a hidden default.

import (
	"fmt"
	"time"

	"github.com/labstack/echo/v5"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

type metricsBody struct {
	From                    string              `json:"from"`
	Until                   string              `json:"until"`
	VerifiedCriteria        int64               `json:"verifiedCriteria"`
	ActionsCompleted        int64               `json:"actionsCompleted"`
	RequirementsVerified    int64               `json:"requirementsVerified"`
	ReviewTurnaroundP50Secs float64             `json:"reviewTurnaroundP50Secs"`
	ReviewTurnaroundP90Secs float64             `json:"reviewTurnaroundP90Secs"`
	FilingOutcomes          int64               `json:"filingOutcomes"`
	EventActivity           []eventKindCountDTO `json:"eventActivity"`
}

type eventKindCountDTO struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
}

func metricsDTO(m matter.WorkspaceMetrics) metricsBody {
	activity := make([]eventKindCountDTO, 0, len(m.EventActivity))
	for _, k := range m.EventActivity {
		activity = append(activity, eventKindCountDTO{Kind: k.Kind, Count: k.Count})
	}
	return metricsBody{
		From: ts(m.From), Until: ts(m.Until),
		VerifiedCriteria: m.VerifiedCriteria, ActionsCompleted: m.ActionsCompleted,
		RequirementsVerified:    m.RequirementsVerified,
		ReviewTurnaroundP50Secs: m.ReviewTurnaroundP50Secs, ReviewTurnaroundP90Secs: m.ReviewTurnaroundP90Secs,
		FilingOutcomes: m.FilingOutcomes, EventActivity: activity,
	}
}

func (s *server) workspaceMetrics(c *echo.Context) error {
	from, err := parseWindowBound(c, "from")
	if err != nil {
		return err
	}
	until, err := parseWindowBound(c, "until")
	if err != nil {
		return err
	}
	if !until.After(from) {
		return fmt.Errorf("%w: the window must satisfy from < until", errBadRequest)
	}
	if until.Sub(from) > metricsMaxWindow {
		return fmt.Errorf("%w: the window exceeds the 366-day bound", errBadRequest)
	}
	m, err := s.Metrics.WorkspaceMetrics(c.Request().Context(), port.WorkspaceMetricsQuery{
		ActorID: actorOf(c), WorkspaceID: c.Param("id"), From: from, Until: until,
	})
	if err != nil {
		return err
	}
	_, err = respond(c, 200, metricsDTO(m), false)
	return err
}

// metricsMaxWindow bounds one aggregation window so the read stays cheap however wide a
// caller asks.
const metricsMaxWindow = 366 * 24 * time.Hour

// parseWindowBound reads one RFC 3339 instant (UTC-normalized) from the query; a missing or
// malformed bound is a client error, never a silent default.
func parseWindowBound(c *echo.Context, name string) (time.Time, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return time.Time{}, fmt.Errorf("%w: both from and until are required, as RFC 3339 instants", errBadRequest)
	}
	t, perr := time.Parse(time.RFC3339, raw)
	if perr != nil {
		return time.Time{}, fmt.Errorf("%w: the window bounds must be RFC 3339 instants", errBadRequest)
	}
	return t.UTC(), nil
}
