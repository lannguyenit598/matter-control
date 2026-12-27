-- name: GrantReviewPackage :exec
INSERT INTO review_packages (id,matter_id,assignment_id,revision,reviewer,workspace_revision,approval_revision,inputs,reason) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9);

-- name: AddReviewPackageFile :exec
INSERT INTO review_package_files(matter_id,assignment_id,package_id,version_id) VALUES ($1,$2,$3,$4);

-- name: AddReviewOutcome :exec
INSERT INTO review_package_outcomes(matter_id,assignment_id,revision,package_id,status,result) VALUES ($1,$2,$3,$4,$5,$6);

-- name: GetReviewPackage :one
SELECT p.*, NOT EXISTS (SELECT 1 FROM assignment_revisions a
 WHERE a.matter_id=p.matter_id AND a.assignment_id=p.assignment_id AND a.revision>p.revision) AS current_inputs
FROM review_packages p WHERE p.id=$1;

-- name: ListReviewGrants :many
SELECT * FROM review_packages WHERE matter_id=$1;

-- name: ListReviewOutcomes :many
SELECT * FROM review_package_outcomes WHERE matter_id=$1;
