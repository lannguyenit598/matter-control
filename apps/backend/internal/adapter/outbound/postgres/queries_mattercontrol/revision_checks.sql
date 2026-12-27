-- name: AddContractRevisionCheck :exec
INSERT INTO contract_revision_checks (matter_id,assignment_id,revision,decision_revision,details) VALUES ($1,$2,$3,$4,$5);

-- name: LinkContractRevisionCheckFile :exec
INSERT INTO contract_check_files(matter_id,assignment_id,revision,version_id,digest,before_id,editor) VALUES ($1,$2,$3,$4,$5,$6,$7);

-- name: ListContractRevisionCheckRows :many
SELECT * FROM contract_revision_checks WHERE matter_id=$1;
