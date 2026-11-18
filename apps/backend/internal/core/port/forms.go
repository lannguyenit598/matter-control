package port

import (
	"context"

	"leonx.me/matter-control/internal/core/domain/matter"
)

// ---------- Registration-form automation (MC-ZCODE-FORM-AUTOMATION-20261111) ----------

// CreateFormTemplateCmd registers one official-form file in the workspace registry. OWNER only,
// receipted at workspace scope. The bytes come from the governing source via the OWNER; the
// system never fabricates government forms.
type CreateFormTemplateCmd struct {
	ActorID             string
	WorkspaceID         string
	FormCode            string
	Title               string
	Filename            string
	GoverningInstrument string
	Content             []byte
	IdempotencyKey      string
	RequestHash         string
}

// ListFormTemplatesQuery reads the workspace registry, newest first; FormCode filters to one
// family when set.
type ListFormTemplatesQuery struct {
	ActorID     string
	WorkspaceID string
	FormCode    string
}

// FormTemplateContentQuery reads one template's bytes for download or render.
type FormTemplateContentQuery struct {
	ActorID     string
	WorkspaceID string
	TemplateID  string
}

// GetFormDataQuery reads one matter's data record for a form family.
type GetFormDataQuery struct {
	ActorID  string
	MatterID string
	FormCode string
}

// CreateFormDataCmd records the matter's typed form data. OWNER/EDITOR only, receipted; one
// record per (matter, form code).
type CreateFormDataCmd struct {
	ActorID        string
	MatterID       string
	FormCode       string
	Fields         map[string]string
	IdempotencyKey string
	RequestHash    string
}

// PatchFormDataCmd revises the record by CAS. Partial saves are allowed; completeness is the
// render step's gate, not the save's.
type PatchFormDataCmd struct {
	ActorID          string
	MatterID         string
	RecordID         string
	Fields           map[string]string
	ExpectedRevision int64
}

// RenderFormCmd fills the chosen template from the matter's data record and stores the result as
// an ordinary document + immutable version. OWNER/EDITOR only, receipted.
type RenderFormCmd struct {
	ActorID        string
	MatterID       string
	TemplateID     string
	IdempotencyKey string
	RequestHash    string
}

// WorkspaceFormTx writes registry rows inside the locked workspace transaction.
type WorkspaceFormTx interface {
	InsertFormTemplate(ctx context.Context, t matter.FormTemplate, content []byte) error
}

// FormTemplateSnapshot reads the registry inside the workspace snapshot.
type FormTemplateSnapshot interface {
	ListFormTemplates(ctx context.Context, w matter.WorkspaceID) ([]matter.FormTemplate, error)
	GetFormTemplate(ctx context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, error)
	GetFormTemplateContent(ctx context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, []byte, error)
}

// FormDataTx reads and writes the matter's data record inside the locked matter transaction.
type FormDataTx interface {
	InsertFormDataRecord(ctx context.Context, r matter.FormDataRecord) error
	SaveFormDataRecord(ctx context.Context, r matter.FormDataRecord, expectedRevision int64) error
	LoadFormDataRecord(ctx context.Context, m matter.MatterID, code matter.FormCode) (matter.FormDataRecord, error)
	LoadFormDataRecordByID(ctx context.Context, m matter.MatterID, id matter.FormDataRecordID) (matter.FormDataRecord, error)
}

// FormService defines the form-automation use cases.
type FormService interface {
	CreateFormTemplate(ctx context.Context, cmd CreateFormTemplateCmd) (matter.FormTemplate, error)
	ListFormTemplates(ctx context.Context, q ListFormTemplatesQuery) ([]matter.FormTemplate, error)
	FormTemplateContent(ctx context.Context, q FormTemplateContentQuery) (matter.FormTemplate, []byte, error)
	GetFormData(ctx context.Context, q GetFormDataQuery) (matter.FormDataRecord, error)
	CreateFormData(ctx context.Context, cmd CreateFormDataCmd) (matter.CreatedResult, error)
	PatchFormData(ctx context.Context, cmd PatchFormDataCmd) (matter.FormDataRecord, error)
	RenderForm(ctx context.Context, cmd RenderFormCmd) (matter.FormRendered, error)
}
