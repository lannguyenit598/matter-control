-- name: AddContractDispatch :exec
INSERT INTO contract_dispatches (matter_id,assignment_id,revision,check_revision,details) VALUES ($1,$2,$3,$4,$5);

-- name: LinkContractDispatchFile :exec
INSERT INTO contract_dispatch_files(matter_id,assignment_id,revision,version_id,digest) VALUES ($1,$2,$3,$4,$5);

-- name: ListContractDispatchRows :many
SELECT * FROM contract_dispatches WHERE matter_id=$1;
