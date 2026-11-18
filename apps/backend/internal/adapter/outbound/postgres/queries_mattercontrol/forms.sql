-- name: InsertFormTemplate :exec
INSERT INTO form_templates (id, workspace_id, form_code, title, filename, governing_instrument, media_type, content, sha256, required_fields, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: ListFormTemplatesOfWorkspace :many
SELECT id, workspace_id, form_code, title, filename, governing_instrument, media_type, sha256, required_fields, created_by, created_at
FROM form_templates WHERE workspace_id = $1 ORDER BY created_at DESC, id DESC;

-- name: GetFormTemplate :one
SELECT id, workspace_id, form_code, title, filename, governing_instrument, media_type, sha256, required_fields, created_by, created_at
FROM form_templates WHERE id = $1 AND workspace_id = $2;

-- name: GetFormTemplateContent :one
SELECT id, workspace_id, form_code, title, filename, governing_instrument, media_type, sha256, required_fields, created_by, created_at, content
FROM form_templates WHERE id = $1 AND workspace_id = $2;

-- name: GetFormDataRecord :one
SELECT id, matter_id, form_code, fields, recorded_by, created_at, updated_at, revision
FROM form_data_records WHERE matter_id = $1 AND form_code = $2;

-- name: GetFormDataRecordByID :one
SELECT id, matter_id, form_code, fields, recorded_by, created_at, updated_at, revision
FROM form_data_records WHERE id = $1 AND matter_id = $2;

-- name: InsertFormDataRecord :exec
INSERT INTO form_data_records (id, matter_id, form_code, fields, recorded_by, created_at, updated_at, revision)
VALUES ($1, $2, $3, $4, $5, $6, $7, 1);

-- name: SaveFormDataRecord :execrows
UPDATE form_data_records SET fields = $3, recorded_by = $4, updated_at = $5, revision = sqlc.arg(expected_revision)::bigint + 1
WHERE id = $1 AND matter_id = $2 AND revision = sqlc.arg(expected_revision)::bigint;
