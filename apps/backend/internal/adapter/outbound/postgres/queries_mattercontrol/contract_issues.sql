-- name: EnsureIssueIdentity :exec
INSERT INTO contract_issues(matter_id,assignment_id,issue_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING;

-- name: AddIssueRevision :exec
INSERT INTO contract_issue_revisions (matter_id,assignment_id,revision,issue_id,brief_revision,depends_on,display_number,classification,proposal)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9);

-- name: AddIssueLocation :exec
INSERT INTO contract_issue_locations(matter_id,assignment_id,revision,ordinal,version_id,reference_text,missing_owner)
VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: AddIssueSource :exec
INSERT INTO contract_issue_sources(matter_id,assignment_id,revision,details) VALUES ($1,$2,$3,$4);

-- name: AddIssueQuestion :exec
INSERT INTO contract_issue_questions(matter_id,assignment_id,revision,details) VALUES ($1,$2,$3,$4);

-- name: AllIssueRevisions :many
SELECT r.*, COALESCE(s.details,'{}')::jsonb AS authority, COALESCE(q.details,'{}')::jsonb AS escalation,
 (SELECT jsonb_agg(jsonb_build_object('Version',COALESCE(l.version_id::text,''),'Reference',l.reference_text,'MissingOwner',COALESCE(l.missing_owner::text,'')) ORDER BY l.ordinal)
 FROM contract_issue_locations l WHERE (l.matter_id,l.assignment_id,l.revision)=(r.matter_id,r.assignment_id,r.revision))::jsonb AS locations
FROM contract_issue_revisions r
LEFT JOIN contract_issue_sources s USING (matter_id,assignment_id,revision)
LEFT JOIN contract_issue_questions q USING (matter_id,assignment_id,revision)
WHERE r.matter_id=$1;
