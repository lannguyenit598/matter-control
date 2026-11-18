package matter

import "time"

// WorkspaceMetrics is the NSM read model (MC-ZCODE-METRICS-20261117): derived counters over
// already-authorized operational data, for pilot measurement only. Nothing here is a legal
// judgement and nothing writes; every counter is recomputed from the same rows the product
// reads, never cached as state.
type WorkspaceMetrics struct {
	// The inclusive-exclusive window the counters cover.
	From  time.Time
	Until time.Time

	// VerifiedCriteria is the North Star candidate: live ACCEPTED assessments (never revoked,
	// never superseded as live decisions) recorded inside the window across the workspace's
	// matters. One accepted independent verification is the unit of delivered trust.
	VerifiedCriteria int64
	// ActionsCompleted counts actions whose completion instant falls in the window.
	ActionsCompleted int64
	// RequirementsVerified is the snapshot count of requirements currently VERIFIED (not
	// windowed: verification_state is the record's current state).
	RequirementsVerified int64
	// ReviewTurnaroundP50Secs/P90Secs: median / 90th percentile of seconds from claim to
	// ACCEPTED assessment, across the window's live accepted decisions.
	ReviewTurnaroundP50Secs float64
	ReviewTurnaroundP90Secs float64
	// FilingOutcomes counts negative/closing outcome observations recorded in the window.
	FilingOutcomes int64
	// EventActivity lists the window's most frequent domain event kinds (bounded top 10) —
	// the coarse operational pulse behind the counters above.
	EventActivity []EventKindCount
}

// EventKindCount is one row of the window's event-kind histogram.
type EventKindCount struct {
	Kind  string
	Count int64
}
