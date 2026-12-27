-- name: InsertAssignmentSplit :exec
INSERT INTO legal_splits (id, matter_id, intake_id)
VALUES ($1, $2, $3);

-- name: InsertAssignmentIdentity :exec
INSERT INTO legal_assignments (id, matter_id, split_id)
VALUES ($1, $2, $3);

-- name: InsertAssignmentRevision :exec
INSERT INTO assignment_revisions (matter_id, assignment_id, revision, operation, title, owner_id, due_at, actor_id, recorded_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: InsertAssignmentAppointment :exec
INSERT INTO assignment_appointments (matter_id, assignment_id, revision, gate, delegate, reason, workspace_revision, membership_revision)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: InsertAssignmentBrief :exec
INSERT INTO assignment_briefs (matter_id, assignment_id, revision, facts, original_id, main_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: InsertAssignmentAnnex :exec
INSERT INTO assignment_annexes (matter_id, assignment_id, revision, version_id)
VALUES ($1, $2, $3, $4);

-- name: InsertAssignmentApproval :exec
INSERT INTO assignment_approvals (matter_id, assignment_id, revision, brief_revision, appointment_revision)
VALUES ($1, $2, $3, $4, $5);

-- name: ListAssignmentRevisions :many
SELECT r.*, a.split_id, s.intake_id,
 COALESCE(b.facts,'{}'::jsonb)::jsonb AS facts,
 COALESCE(b.original_id::text,'')::text AS original_id, COALESCE(b.main_id::text,'')::text AS main_id,
 COALESCE((SELECT jsonb_agg(x.version_id ORDER BY x.version_id) FROM assignment_annexes x
 WHERE x.matter_id=r.matter_id AND x.assignment_id=r.assignment_id AND x.revision=r.revision),'[]'::jsonb)::jsonb AS annexes,
 COALESCE(p.gate,'')::text AS gate, COALESCE(p.delegate::text,'')::text AS delegate,
 COALESCE(p.reason,'')::text AS reason, COALESCE(p.workspace_revision,0)::bigint AS workspace_revision,
 COALESCE(p.membership_revision,0)::bigint AS membership_revision,
 COALESCE(d.brief_revision,0)::bigint AS brief_revision, COALESCE(d.appointment_revision,0)::bigint AS appointment_revision
FROM assignment_revisions r JOIN legal_assignments a ON a.id=r.assignment_id AND a.matter_id=r.matter_id
JOIN legal_splits s ON s.id=a.split_id AND s.matter_id=a.matter_id
LEFT JOIN assignment_briefs b ON b.matter_id=r.matter_id AND b.assignment_id=r.assignment_id AND b.revision=r.revision
LEFT JOIN assignment_appointments p ON p.matter_id=r.matter_id AND p.assignment_id=r.assignment_id AND p.revision=r.revision
LEFT JOIN assignment_approvals d ON d.matter_id=r.matter_id AND d.assignment_id=r.assignment_id AND d.revision=r.revision
WHERE r.matter_id=$1 ORDER BY r.assignment_id,r.revision;
