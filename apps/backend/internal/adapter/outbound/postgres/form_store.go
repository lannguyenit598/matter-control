package postgres

// MC-ZCODE-FORM-AUTOMATION-20261111 adapter: the workspace registry (form templates) inside the
// locked workspace transaction, and the matter's typed form-data record inside the locked matter
// transaction. Template bytes live in the registry row (small, bounded); merged output bytes go
// to the object store as ordinary document versions.

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"leonx.me/matter-control/internal/adapter/outbound/postgres/mcsqlc"
	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

var (
	_ port.WorkspaceFormTx      = (*pgWorkspaceTx)(nil)
	_ port.FormTemplateSnapshot = (*pgWorkspaceTx)(nil)
	_ port.FormDataTx           = (*pgMatterTx)(nil)
)

// formTemplateFrom maps one generated query row onto the domain value; every product query over
// form_templates selects the same column set.
func formTemplateFrom(id, workspaceID, formCode, title, filename, governingInstrument, mediaType, sha256, createdBy string, requiredFields []byte, createdAt time.Time, latest bool) matter.FormTemplate {
	var fields []string
	_ = json.Unmarshal(requiredFields, &fields) // stored only by the service
	return matter.FormTemplate{
		ID: matter.FormTemplateID(id), WorkspaceID: matter.WorkspaceID(workspaceID),
		FormCode: matter.FormCode(formCode), Title: title, Filename: filename,
		GoverningInstrument: governingInstrument, MediaType: mediaType, SHA256: sha256,
		RequiredFields: fields, CreatedBy: matter.ActorID(createdBy), CreatedAt: createdAt.UTC(),
		Latest: latest,
	}
}

func (t *pgWorkspaceTx) InsertFormTemplate(ctx context.Context, tm matter.FormTemplate, content []byte) error {
	fields, err := json.Marshal(tm.RequiredFields)
	if err != nil {
		return err
	}
	return mapMatterError(t.q.InsertFormTemplate(ctx, mcsqlc.InsertFormTemplateParams{
		ID: tm.ID.String(), WorkspaceID: tm.WorkspaceID.String(), FormCode: string(tm.FormCode),
		Title: tm.Title, Filename: tm.Filename, GoverningInstrument: tm.GoverningInstrument,
		MediaType: tm.MediaType, Content: content, Sha256: tm.SHA256, RequiredFields: fields,
		CreatedBy: tm.CreatedBy.String(), CreatedAt: tm.CreatedAt,
	}))
}

func (t *pgWorkspaceTx) ListFormTemplates(ctx context.Context, w matter.WorkspaceID) ([]matter.FormTemplate, error) {
	rows, err := t.q.ListFormTemplatesOfWorkspace(ctx, w.String())
	if err != nil {
		return nil, mapMatterError(err)
	}
	out := make([]matter.FormTemplate, 0, len(rows))
	// Rows arrive newest first: the first row of each form family is that family's current
	// template; older rows stay for provenance and keep rendering available.
	seen := map[string]bool{}
	for _, r := range rows {
		tm := formTemplateFrom(r.ID, r.WorkspaceID, r.FormCode, r.Title, r.Filename, r.GoverningInstrument, r.MediaType, r.Sha256, r.CreatedBy, r.RequiredFields, r.CreatedAt, !seen[r.FormCode])
		seen[r.FormCode] = true
		out = append(out, tm)
	}
	return out, nil
}

func (t *pgWorkspaceTx) GetFormTemplate(ctx context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, error) {
	r, err := t.q.GetFormTemplate(ctx, mcsqlc.GetFormTemplateParams{ID: id.String(), WorkspaceID: w.String()})
	if err != nil {
		return matter.FormTemplate{}, mapMatterError(err)
	}
	return formTemplateFrom(r.ID, r.WorkspaceID, r.FormCode, r.Title, r.Filename, r.GoverningInstrument, r.MediaType, r.Sha256, r.CreatedBy, r.RequiredFields, r.CreatedAt, false), nil
}

func (t *pgWorkspaceTx) GetFormTemplateContent(ctx context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, []byte, error) {
	r, err := t.q.GetFormTemplateContent(ctx, mcsqlc.GetFormTemplateContentParams{ID: id.String(), WorkspaceID: w.String()})
	if err != nil {
		return matter.FormTemplate{}, nil, mapMatterError(err)
	}
	return formTemplateFrom(r.ID, r.WorkspaceID, r.FormCode, r.Title, r.Filename, r.GoverningInstrument, r.MediaType, r.Sha256, r.CreatedBy, r.RequiredFields, r.CreatedAt, false), r.Content, nil
}

func formDataFromRow(r mcsqlc.FormDataRecord) matter.FormDataRecord {
	fields := map[string]string{}
	_ = json.Unmarshal(r.Fields, &fields) // stored only by the service
	return matter.FormDataRecord{
		ID: matter.FormDataRecordID(r.ID), MatterID: matter.MatterID(r.MatterID),
		FormCode: matter.FormCode(r.FormCode), Fields: fields, RecordedBy: matter.ActorID(r.RecordedBy),
		CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC(), Revision: r.Revision,
	}
}

func (t *pgMatterTx) InsertFormDataRecord(ctx context.Context, r matter.FormDataRecord) error {
	fields, err := json.Marshal(r.Fields)
	if err != nil {
		return err
	}
	return mapMatterError(t.q.InsertFormDataRecord(ctx, mcsqlc.InsertFormDataRecordParams{
		ID: r.ID.String(), MatterID: r.MatterID.String(), FormCode: string(r.FormCode),
		Fields: fields, RecordedBy: r.RecordedBy.String(), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}))
}

func (t *pgMatterTx) SaveFormDataRecord(ctx context.Context, r matter.FormDataRecord, expectedRevision int64) error {
	fields, err := json.Marshal(r.Fields)
	if err != nil {
		return err
	}
	rows, err := t.q.SaveFormDataRecord(ctx, mcsqlc.SaveFormDataRecordParams{
		ID: r.ID.String(), MatterID: r.MatterID.String(), Fields: fields,
		RecordedBy: r.RecordedBy.String(), UpdatedAt: r.UpdatedAt, ExpectedRevision: expectedRevision,
	})
	if err != nil {
		return mapMatterError(err)
	}
	if rows == 0 {
		return port.ErrPreconditionFailed
	}
	return nil
}

func (t *pgMatterTx) LoadFormDataRecord(ctx context.Context, m matter.MatterID, code matter.FormCode) (matter.FormDataRecord, error) {
	r, err := t.q.GetFormDataRecord(ctx, mcsqlc.GetFormDataRecordParams{MatterID: m.String(), FormCode: string(code)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return matter.FormDataRecord{}, port.ErrNotFound
		}
		return matter.FormDataRecord{}, mapMatterError(err)
	}
	return formDataFromRow(r), nil
}

func (t *pgMatterTx) LoadFormDataRecordByID(ctx context.Context, m matter.MatterID, id matter.FormDataRecordID) (matter.FormDataRecord, error) {
	r, err := t.q.GetFormDataRecordByID(ctx, mcsqlc.GetFormDataRecordByIDParams{ID: id.String(), MatterID: m.String()})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return matter.FormDataRecord{}, port.ErrNotFound
		}
		return matter.FormDataRecord{}, mapMatterError(err)
	}
	return formDataFromRow(r), nil
}
