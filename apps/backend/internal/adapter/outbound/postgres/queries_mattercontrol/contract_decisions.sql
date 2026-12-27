-- name: AddDecisionSet :exec
INSERT INTO contract_decision_sets (matter_id,assignment_id,revision,package_id,appointment_revision,approval_revision) VALUES ($1,$2,$3,$4,$5,$6);

-- name: AddDecision :exec
INSERT INTO contract_decisions(matter_id,assignment_id,revision,issue_id,issue_revision,ordinal,choice,terms) VALUES ($1,$2,$3,$4,$5,$6,$7,$8);

-- name: ListDecisions :many
SELECT d.*, s.package_id,s.appointment_revision,s.approval_revision
FROM contract_decisions d JOIN contract_decision_sets s USING (matter_id,assignment_id,revision)
WHERE d.matter_id=$1 ORDER BY d.assignment_id,d.revision,d.ordinal;
