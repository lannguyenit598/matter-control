-- MC-ZCODE-METRICS-20261117: workspace NSM counters over the half-open (from, until] window.
-- Read-only aggregation across the workspace's matters; no new tables, no new grant class.

-- name: CountVerifiedAssessmentsOfWorkspace :one
SELECT count(*)::bigint AS n
FROM assessments a
JOIN matters m ON m.id = a.matter_id
WHERE m.workspace_id = $1 AND a.verdict = 'ACCEPTED' AND a.revoked_at IS NULL AND a.superseded_by IS NULL
  AND a.recorded_at > sqlc.arg(from_ts)::timestamptz AND a.recorded_at <= sqlc.arg(until_ts)::timestamptz;

-- name: CountActionsCompletedOfWorkspace :one
SELECT count(*)::bigint AS n
FROM actions a
JOIN matters m ON m.id = a.matter_id
WHERE m.workspace_id = $1 AND a.completed_at IS NOT NULL
  AND a.completed_at > sqlc.arg(from_ts)::timestamptz AND a.completed_at <= sqlc.arg(until_ts)::timestamptz;

-- name: CountRequirementsVerifiedOfWorkspace :one
SELECT count(*)::bigint AS n
FROM requirements r
JOIN matters m ON m.id = r.matter_id
WHERE m.workspace_id = $1 AND r.verification_state = 'VERIFIED';

-- name: ReviewTurnaroundOfWorkspace :one
SELECT COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (a.recorded_at - c.claimed_at))), 0)::float8 AS p50_secs,
       COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (a.recorded_at - c.claimed_at))), 0)::float8 AS p90_secs
FROM assessments a
JOIN matters m ON m.id = a.matter_id
JOIN evidence_claims c ON c.matter_id = a.matter_id AND c.id = a.claim_id
WHERE m.workspace_id = $1 AND a.verdict = 'ACCEPTED' AND a.revoked_at IS NULL AND a.superseded_by IS NULL
  AND a.recorded_at > sqlc.arg(from_ts)::timestamptz AND a.recorded_at <= sqlc.arg(until_ts)::timestamptz;

-- name: CountFilingOutcomesOfWorkspace :one
SELECT count(*)::bigint AS n
FROM filing_observations o
JOIN matters m ON m.id = o.matter_id
WHERE m.workspace_id = $1 AND o.kind IN ('NEGATIVE_OUTCOME', 'CLOSE_NEGATIVE')
  AND o.observed_at > sqlc.arg(from_ts)::timestamptz AND o.observed_at <= sqlc.arg(until_ts)::timestamptz;

-- name: WorkspaceEventActivity :many
SELECT e.type AS kind, count(*)::bigint AS n
FROM domain_events e
JOIN matters m ON m.id = e.matter_id
WHERE m.workspace_id = $1 AND e.recorded_at > sqlc.arg(from_ts)::timestamptz AND e.recorded_at <= sqlc.arg(until_ts)::timestamptz
GROUP BY e.type
ORDER BY n DESC, kind ASC
LIMIT 10;
