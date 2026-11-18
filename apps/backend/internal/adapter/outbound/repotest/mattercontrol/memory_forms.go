package mattercontrol

// MC-ZCODE-FORM-AUTOMATION-20261111 memory double: the workspace form-template registry and the
// matter's typed form-data records over the same in-memory store, mirroring the postgres adapter
// semantics (rows replaced whole on write; CAS save refuses a stale expected revision).

import (
	"context"
	"fmt"
	"sort"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

var (
	_ port.WorkspaceFormTx      = (*memWorkspaceTx)(nil)
	_ port.FormTemplateSnapshot = (*memWorkspaceTx)(nil)
	_ port.FormDataTx           = (*memTx)(nil)
)

func (t *memWorkspaceTx) InsertFormTemplate(_ context.Context, tmpl matter.FormTemplate, content []byte) error {
	if err := t.fail("form_template_insert"); err != nil {
		return err
	}
	t.store.formTemplates[tmpl.ID] = tmpl
	t.store.formTemplateBytes[tmpl.ID] = append([]byte(nil), content...)
	return nil
}

func (t *memWorkspaceTx) ListFormTemplates(_ context.Context, w matter.WorkspaceID) ([]matter.FormTemplate, error) {
	out := make([]matter.FormTemplate, 0)
	for _, v := range t.store.formTemplates {
		if v.WorkspaceID == w {
			out = append(out, v)
		}
	}
	// Newest first, matching the postgres registry ordering; the first row of each family is
	// that family's current template.
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (t *memWorkspaceTx) GetFormTemplate(_ context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, error) {
	v, ok := t.store.formTemplates[id]
	if !ok || v.WorkspaceID != w {
		return matter.FormTemplate{}, port.ErrNotFound
	}
	return v, nil
}

func (t *memWorkspaceTx) GetFormTemplateContent(_ context.Context, w matter.WorkspaceID, id matter.FormTemplateID) (matter.FormTemplate, []byte, error) {
	v, ok := t.store.formTemplates[id]
	if !ok || v.WorkspaceID != w {
		return matter.FormTemplate{}, nil, port.ErrNotFound
	}
	content, ok := t.store.formTemplateBytes[id]
	if !ok {
		return matter.FormTemplate{}, nil, port.ErrNotFound
	}
	return v, append([]byte(nil), content...), nil
}

func (t *memTx) InsertFormDataRecord(_ context.Context, r matter.FormDataRecord) error {
	if err := t.fail("form_data_insert"); err != nil {
		return err
	}
	t.store.formDataRecords[r.ID] = r
	return nil
}

// SaveFormDataRecord revises the record by CAS: a stale expected revision is the house
// precondition failure, mirroring the postgres adapter's zero-rows outcome.
func (t *memTx) SaveFormDataRecord(_ context.Context, r matter.FormDataRecord, expectedRevision int64) error {
	if err := t.fail("form_data_save"); err != nil {
		return err
	}
	cur, ok := t.store.formDataRecords[r.ID]
	if !ok || cur.MatterID != r.MatterID {
		return port.ErrNotFound
	}
	if cur.Revision != expectedRevision {
		return fmt.Errorf("form data record %s: %w (revision %d, expected %d)",
			r.ID, port.ErrPreconditionFailed, cur.Revision, expectedRevision)
	}
	// The postgres CAS bumps the revision in the same statement (`revision = expected + 1`);
	// the memory double mirrors that, so the stored row advances even though the caller's copy
	// still carries the old revision.
	r.Revision = expectedRevision + 1
	t.store.formDataRecords[r.ID] = r
	return nil
}

func (t *memTx) LoadFormDataRecord(_ context.Context, m matter.MatterID, code matter.FormCode) (matter.FormDataRecord, error) {
	// Injected non-NotFound failure (Store.FailAt = "form_data_load") drives the F-BE-03
	// regression: a transient load error must abort the command, never look like absence.
	if err := t.fail("form_data_load"); err != nil {
		return matter.FormDataRecord{}, err
	}
	for _, r := range t.store.formDataRecords {
		if r.MatterID == m && r.FormCode == code {
			return r, nil
		}
	}
	return matter.FormDataRecord{}, port.ErrNotFound
}

func (t *memTx) LoadFormDataRecordByID(_ context.Context, m matter.MatterID, id matter.FormDataRecordID) (matter.FormDataRecord, error) {
	r, ok := t.store.formDataRecords[id]
	if !ok || r.MatterID != m {
		return matter.FormDataRecord{}, port.ErrNotFound
	}
	return r, nil
}
