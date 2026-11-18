-- +goose Up
-- MC-ZCODE-FORM-AUTOMATION-20261111 (direction B, PO GO same day): registration-form automation
-- for legal teams. form_templates is the workspace-scoped registry of OFFICIAL form files the
-- OWNER uploads from the governing source (the system never fabricates government forms); a form
-- code's latest row is current, older rows stay for provenance. form_data_records is one typed,
-- CAS-revised data record per (matter, form code); values are deterministic merge inputs only —
-- filling never guesses and never advises (Luật AI 134/2025 Điều 11: no AI-generated content).

CREATE TABLE form_templates (
    id                   UUID PRIMARY KEY,
    workspace_id         UUID NOT NULL REFERENCES workspaces,
    form_code            TEXT NOT NULL CHECK (form_code IN ('CHANGE_LEGAL_REP')),
    title                TEXT NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 300),
    filename             TEXT NOT NULL,
    governing_instrument TEXT NOT NULL DEFAULT '',
    media_type           TEXT NOT NULL,
    content              BYTEA NOT NULL CHECK (octet_length(content) <= 2097152),
    sha256               TEXT NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    required_fields      JSONB NOT NULL DEFAULT '[]',
    created_by           UUID NOT NULL REFERENCES users,
    created_at           TIMESTAMPTZ NOT NULL,
    UNIQUE (workspace_id, id)
);

CREATE INDEX form_templates_ws_idx ON form_templates (workspace_id, form_code, created_at DESC, id DESC);

CREATE TABLE form_data_records (
    id          UUID PRIMARY KEY,
    matter_id   UUID NOT NULL REFERENCES matters,
    form_code   TEXT NOT NULL CHECK (form_code IN ('CHANGE_LEGAL_REP')),
    fields      JSONB NOT NULL,
    recorded_by UUID NOT NULL REFERENCES users,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    revision    BIGINT NOT NULL DEFAULT 1,
    UNIQUE (matter_id, form_code)
);

-- +goose Down
DROP TABLE IF EXISTS form_data_records;
DROP TABLE IF EXISTS form_templates;
