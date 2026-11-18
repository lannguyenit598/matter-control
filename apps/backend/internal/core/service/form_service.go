package service

// MC-ZCODE-FORM-AUTOMATION-20261111 (direction B, PO GO same day): registration-form automation.
// The workspace registry holds OFFICIAL form files the OWNER uploads from the governing source —
// the system never fabricates government forms. Rendering fills the chosen template from the
// matter's typed data record deterministically and stores the result as an ordinary document +
// immutable version; a designated verifier reviews it through the existing evidence mechanics
// before anyone treats it as ready to file. Nothing here guesses, advises, or uses AI.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/policy"
	"leonx.me/matter-control/internal/core/port"
)

const (
	// formTemplateMaxBytes bounds one registered template file (a .docx is small; the cap is a
	// hard server guard, not a hint).
	formTemplateMaxBytes = 2 << 20
	// formRenderMaxBytes bounds one merged output.
	formRenderMaxBytes = 8 << 20
	// formNameMaxLength mirrors the display limit for generated document names.
	formNameMaxLength = 300
)

// Forms is the form-automation service: workspace registry + matter data records + deterministic
// rendering on the shared transaction spine.
type Forms struct {
	store   port.WorkspaceStore
	w       *WorkService
	objects port.ObjectStore
	ids     port.RecordIDGenerator
	keyAge  matter.KeyAgePolicy
}

// NewFormService builds the service on the shared spine, the object store and the workspace
// store (the registry is workspace-scoped, like playbooks).
func NewFormService(store port.WorkspaceStore, w *WorkService, objects port.ObjectStore, ids port.RecordIDGenerator) *Forms {
	return &Forms{store: store, w: w, objects: objects, ids: ids}
}

func workspaceFormTx(tx port.WorkspaceTx) (port.WorkspaceFormTx, error) {
	t, ok := tx.(port.WorkspaceFormTx)
	if !ok {
		return nil, fmt.Errorf("workspace transaction does not support form templates")
	}
	return t, nil
}

func matterFormTx(env *workEnv) (port.FormDataTx, error) {
	t, ok := env.tx.(port.FormDataTx)
	if !ok {
		return nil, fmt.Errorf("matter transaction does not support form data")
	}
	return t, nil
}

func formCodeOf(raw string) (matter.FormCode, error) {
	code, err := matter.ParseFormCode(raw)
	if err != nil {
		return "", rejected("unknown-form-code", "formCode must be CHANGE_LEGAL_REP")
	}
	return code, nil
}

func workspaceReadAccess(tx port.WorkspaceTx, ctx context.Context, actor matter.ActorID) policy.WorkspaceAccess {
	wm, wmErr := tx.WorkspaceMembershipOf(ctx, actor)
	wa := policy.WorkspaceAccess{}
	if wmErr == nil && wm.Status == matter.StatusActive {
		wa.WorkspaceFound, wa.WorkspaceRole = true, wm.Role
	}
	return wa
}

// CreateFormTemplate registers one official-form file. OWNER only, receipted at workspace scope
// (mirroring playbook creation, minus the workspace-header CAS: inserting a registry row never
// touches the workspace header). The template's merge tokens are scanned once and stored, and
// every token must belong to the form family's closed field set.
func (s *Forms) CreateFormTemplate(ctx context.Context, cmd port.CreateFormTemplateCmd) (matter.FormTemplate, error) {
	actor, key, hash, err := parseReceiptInputs(cmd.ActorID, cmd.IdempotencyKey, cmd.RequestHash)
	if err != nil {
		return matter.FormTemplate{}, err
	}
	wsID, err := matter.NewWorkspaceID(cmd.WorkspaceID)
	if err != nil {
		return matter.FormTemplate{}, err
	}
	code, err := formCodeOf(cmd.FormCode)
	if err != nil {
		return matter.FormTemplate{}, err
	}
	title, err := matter.NewDisplayName(cmd.Title, "title")
	if err != nil {
		return matter.FormTemplate{}, err
	}
	filename, err := cleanFilename(cmd.Filename)
	if err != nil {
		return matter.FormTemplate{}, err
	}
	if !strings.HasSuffix(strings.ToLower(filename), ".docx") {
		return matter.FormTemplate{}, rejected("invalid-template", "the registry accepts only .docx template files")
	}
	instrument := strings.TrimSpace(cmd.GoverningInstrument)
	if utf8.RuneCountInString(instrument) > 300 {
		return matter.FormTemplate{}, rejected("invalid-instrument", "the governing instrument note is over the 300-character limit")
	}
	if len(cmd.Content) == 0 {
		return matter.FormTemplate{}, rejected("invalid-template", "the template file is empty")
	}
	if len(cmd.Content) > formTemplateMaxBytes {
		return matter.FormTemplate{}, rejected("too-large", "the template file exceeds the 2 MiB registry limit")
	}
	codes, err := scanDocxTokens(cmd.Content)
	if err != nil {
		return matter.FormTemplate{}, err
	}
	if len(codes) == 0 {
		return matter.FormTemplate{}, rejected("no-merge-fields", "the template contains no {{FIELD}} merge tokens; add them in the official file before registering it")
	}
	known := map[string]bool{}
	for _, c := range matter.FormFieldCodes(code) {
		known[string(c)] = true
	}
	var invalid []string
	for _, c := range codes {
		if !known[c] {
			invalid = append(invalid, c)
		}
	}
	if len(invalid) > 0 {
		sort.Strings(invalid)
		return matter.FormTemplate{}, &matter.RejectedError{Code: "unknown-field", Message: "the template references fields outside the form family: " + strings.Join(invalid, ", ")}
	}
	// The receipt fingerprint covers the parsed intent and the exact template bytes.
	bound := sha256.Sum256([]byte(string(hash) + "|" + hex.EncodeToString(cmd.Content)))
	reqHash, err := matter.NewRequestHash(hex.EncodeToString(bound[:]))
	if err != nil {
		return matter.FormTemplate{}, err
	}
	sum := sha256.Sum256(cmd.Content)
	var out matter.FormTemplate
	werr := s.store.ExecuteWorkspace(ctx, wsID, func(tx port.WorkspaceTx) error {
		wCmd := tx.WCmd()
		wa := workspaceReadAccess(tx, ctx, actor)
		// Replay first: the stored outcome replays byte-stably (§2.1), then the row is
		// re-read so a replay answers with the same registry row.
		rcpt, rcptErr := tx.Receipt(ctx, actor, key)
		if rcptErr != nil && !errors.Is(rcptErr, port.ErrNotFound) {
			return rcptErr
		}
		if rcptErr == nil {
			if d := policy.DecideWorkspaceRead(wa); !d.Allowed {
				return port.ErrNotFound
			}
			if rcpt.Kind != matter.SnapshotCreated || rcpt.CreatedSnapshot == nil || rcpt.ScopeKind != matter.ScopeWorkspace {
				return matter.ErrSnapshotKind
			}
			if rcpt.RequestHash != reqHash {
				return port.ErrIdempotencyKeyReuse
			}
			if err := s.keyAge.Check(key, wCmd); err != nil {
				return err
			}
			snap, ok := tx.(port.FormTemplateSnapshot)
			if !ok {
				return fmt.Errorf("workspace transaction does not support form templates")
			}
			row, lerr := snap.GetFormTemplate(ctx, wsID, matter.FormTemplateID(rcpt.CreatedSnapshot.ID))
			if lerr != nil {
				return lerr
			}
			// A late replay must not flag itself Latest over a newer family row (F-BE-04):
			// recompute the flag exactly the way the registry list does.
			family, lerr := snap.ListFormTemplates(ctx, wsID)
			if lerr != nil {
				return lerr
			}
			markFamilyLatest(family)
			row.Latest = false
			for i := range family {
				if family[i].ID == row.ID {
					row.Latest = family[i].Latest
				}
			}
			row.Replayed = true
			out = row
			return nil
		}
		if d := policy.DecideWorkspaceAdmin(wa); !d.Allowed {
			if d.Hidden {
				return port.ErrNotFound
			}
			return port.ErrForbidden
		}
		if err := s.keyAge.Check(key, wCmd); err != nil {
			return err
		}
		t, err := workspaceFormTx(tx)
		if err != nil {
			return err
		}
		template := matter.FormTemplate{
			ID: matter.FormTemplateID(s.ids.NewRecordID()), WorkspaceID: wsID, FormCode: code, Title: title,
			Filename: filename, GoverningInstrument: instrument,
			MediaType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			SHA256:    hex.EncodeToString(sum[:]), RequiredFields: codes, CreatedBy: actor, CreatedAt: wCmd,
		}
		if err := t.InsertFormTemplate(ctx, template, cmd.Content); err != nil {
			return err
		}
		template.Latest = true
		out = template
		created := matter.CreatedResult{Kind: "FORM_TEMPLATE", ID: template.ID.String(), Seq: 0, RecordedAt: wCmd}
		if err := tx.StoreReceipt(ctx, matter.Receipt{
			ActorID: actor, IdempotencyKey: key, RequestHash: reqHash, ScopeKind: matter.ScopeWorkspace,
			WorkspaceID: wsID, StatusCode: 201, CommittedAt: wCmd, Kind: matter.SnapshotCreated, CreatedSnapshot: &created,
		}); err != nil {
			return err
		}
		return tx.RecordSecurityAudit(ctx, matter.SecurityAuditEntry{
			ClientIP: port.RequestMetaFromContext(ctx).ClientIP, RequestID: port.RequestMetaFromContext(ctx).RequestID,
			EventID: s.ids.NewRecordID(), OccurredAt: wCmd, Actor: actor,
			Operation: "CREATE_FORM_TEMPLATE", Outcome: "OK",
			RequestedResourceKind: "WORKSPACE", RequestedIDHash: matter.HashID(wsID.String()),
		})
	})
	if werr != nil {
		return matter.FormTemplate{}, fmt.Errorf("create form template: %w", werr)
	}
	return out, nil
}

// markFamilyLatest sets Latest on the newest row of each form family, matching the registry
// list ordering (newest first) — the single source of the flag's meaning.
func markFamilyLatest(rows []matter.FormTemplate) {
	seen := map[matter.FormCode]bool{}
	for i := range rows {
		latest := !seen[rows[i].FormCode]
		rows[i].Latest = latest
		seen[rows[i].FormCode] = true
	}
}

// ListFormTemplates reads the workspace registry, newest first, with the per-family latest flag;
// FormCode filters to one family when set.
func (s *Forms) ListFormTemplates(ctx context.Context, q port.ListFormTemplatesQuery) ([]matter.FormTemplate, error) {
	wsID, err := matter.NewWorkspaceID(q.WorkspaceID)
	if err != nil {
		return nil, err
	}
	actor, err := matter.NewActorID(q.ActorID)
	if err != nil {
		return nil, err
	}
	var out []matter.FormTemplate
	err = s.store.ExecuteWorkspace(ctx, wsID, func(tx port.WorkspaceTx) error {
		if d := policy.DecideWorkspaceRead(workspaceReadAccess(tx, ctx, actor)); !d.Allowed {
			return port.ErrNotFound
		}
		snap, ok := tx.(port.FormTemplateSnapshot)
		if !ok {
			return fmt.Errorf("workspace transaction does not support form templates")
		}
		rows, err := snap.ListFormTemplates(ctx, wsID)
		if err != nil {
			return err
		}
		markFamilyLatest(rows)
		if q.FormCode != "" {
			code, cerr := formCodeOf(q.FormCode)
			if cerr != nil {
				return cerr
			}
			for i := range rows {
				if rows[i].FormCode == code {
					out = append(out, rows[i])
				}
			}
			return nil
		}
		out = rows
		return nil
	})
	return out, err
}

// FormTemplateContent reads one template's bytes for download.
func (s *Forms) FormTemplateContent(ctx context.Context, q port.FormTemplateContentQuery) (matter.FormTemplate, []byte, error) {
	wsID, err := matter.NewWorkspaceID(q.WorkspaceID)
	if err != nil {
		return matter.FormTemplate{}, nil, err
	}
	actor, err := matter.NewActorID(q.ActorID)
	if err != nil {
		return matter.FormTemplate{}, nil, err
	}
	var tmpl matter.FormTemplate
	var content []byte
	werr := s.store.ExecuteWorkspace(ctx, wsID, func(tx port.WorkspaceTx) error {
		if d := policy.DecideWorkspaceRead(workspaceReadAccess(tx, ctx, actor)); !d.Allowed {
			return port.ErrNotFound
		}
		snap, ok := tx.(port.FormTemplateSnapshot)
		if !ok {
			return fmt.Errorf("workspace transaction does not support form templates")
		}
		tmpl, content, err = snap.GetFormTemplateContent(ctx, wsID, matter.FormTemplateID(q.TemplateID))
		return err
	})
	if werr != nil {
		return matter.FormTemplate{}, nil, werr
	}
	return tmpl, content, nil
}

// GetFormData reads one matter's data record for a form family; no record is a plain 404.
func (s *Forms) GetFormData(ctx context.Context, q port.GetFormDataQuery) (matter.FormDataRecord, error) {
	code, err := formCodeOf(q.FormCode)
	if err != nil {
		return matter.FormDataRecord{}, err
	}
	var out matter.FormDataRecord
	werr := s.w.execute(ctx, q.ActorID, q.MatterID, "GET_FORM_DATA", policy.DecideReadRequirement, func(env *workEnv) error {
		t, err := matterFormTx(env)
		if err != nil {
			return err
		}
		out, err = t.LoadFormDataRecord(ctx, env.header.MatterID, code)
		return err
	})
	return out, werr
}

// CreateFormData records the matter's typed form data for one family, receipted. One record per
// (matter, form code): a second create is a rejection, the revision path is PATCH.
func (s *Forms) CreateFormData(ctx context.Context, cmd port.CreateFormDataCmd) (matter.CreatedResult, error) {
	actor, key, hash, err := parseReceiptInputs(cmd.ActorID, cmd.IdempotencyKey, cmd.RequestHash)
	if err != nil {
		return matter.CreatedResult{}, err
	}
	code, err := formCodeOf(cmd.FormCode)
	if err != nil {
		return matter.CreatedResult{}, err
	}
	fields, err := matter.ValidateFormFields(code, cmd.Fields)
	if err != nil {
		return matter.CreatedResult{}, err
	}
	var out matter.CreatedResult
	werr := s.w.execute(ctx, cmd.ActorID, cmd.MatterID, "CREATE_FORM_DATA", policy.DecideCreateRequirement, func(env *workEnv) error {
		t, err := matterFormTx(env)
		if err != nil {
			return err
		}
		out, err = s.w.createdReceipt(ctx, env, actor, key, hash, func() (matter.CreatedResult, error) {
			// Replay first (§2.1): the receipt check above answers a repeated command
			// byte-stably; only a fresh command reaches the existence gate. A transient load
			// failure is not "absent" — it aborts instead of inserting (F-BE-03).
			if _, lerr := t.LoadFormDataRecord(ctx, env.header.MatterID, code); lerr == nil {
				return matter.CreatedResult{}, rejected("already-exists", "this matter already has a data record for this form; revise it instead")
			} else if !errors.Is(lerr, port.ErrNotFound) {
				return matter.CreatedResult{}, lerr
			}
			r := matter.FormDataRecord{
				ID: matter.FormDataRecordID(env.ids.NewRecordID()), MatterID: env.header.MatterID, FormCode: code,
				Fields: fields, RecordedBy: env.actor, CreatedAt: env.tCmd, UpdatedAt: env.tCmd, Revision: 1,
			}
			if err := t.InsertFormDataRecord(ctx, r); err != nil {
				return matter.CreatedResult{}, err
			}
			seq, err := env.emit(ctx, "form_data.created", "FORM_DATA", r.ID.String(), "", nil,
				map[string]any{"formCode": string(code)}, nil)
			if err != nil {
				return matter.CreatedResult{}, err
			}
			return matter.CreatedResult{Kind: "FORM_DATA", ID: r.ID.String(), Seq: seq}, nil
		})
		return err
	})
	if werr != nil {
		return matter.CreatedResult{}, werr
	}
	return out, nil
}

// PatchFormData revises the record by CAS. Partial saves are allowed; completeness is the render
// step's gate, not the save's.
func (s *Forms) PatchFormData(ctx context.Context, cmd port.PatchFormDataCmd) (matter.FormDataRecord, error) {
	var out matter.FormDataRecord
	werr := s.w.execute(ctx, cmd.ActorID, cmd.MatterID, "PATCH_FORM_DATA", policy.DecideCreateRequirement, func(env *workEnv) error {
		t, err := matterFormTx(env)
		if err != nil {
			return err
		}
		current, err := t.LoadFormDataRecordByID(ctx, env.header.MatterID, matter.FormDataRecordID(cmd.RecordID))
		if err != nil {
			return err
		}
		// The house CAS discipline: a missing If-Match is 428, a stale tag is 412.
		if cmd.ExpectedRevision == 0 {
			return port.ErrPreconditionRequired
		}
		if current.Revision != cmd.ExpectedRevision {
			return port.ErrPreconditionFailed
		}
		fields, err := matter.ValidateFormFields(current.FormCode, cmd.Fields)
		if err != nil {
			return err
		}
		updated := current
		updated.Fields = fields
		updated.RecordedBy = env.actor
		updated.UpdatedAt = env.tCmd
		if err := t.SaveFormDataRecord(ctx, updated, cmd.ExpectedRevision); err != nil {
			return err
		}
		updated.Revision = cmd.ExpectedRevision + 1
		if _, err := env.emit(ctx, "form_data.updated", "FORM_DATA", updated.ID.String(), "",
			map[string]any{"revision": cmd.ExpectedRevision},
			map[string]any{"revision": updated.Revision}, nil); err != nil {
			return err
		}
		out = updated
		return nil
	})
	if werr != nil {
		return matter.FormDataRecord{}, werr
	}
	return out, nil
}

// RenderForm fills the chosen template from the matter's data record and stores the result as an
// ordinary document + immutable version, receipted. A newer template row for the same family
// warns in the answer; a missing value or unknown token is a rejection, never a half-filled form.
func (s *Forms) RenderForm(ctx context.Context, cmd port.RenderFormCmd) (matter.FormRendered, error) {
	actor, key, hash, err := parseReceiptInputs(cmd.ActorID, cmd.IdempotencyKey, cmd.RequestHash)
	if err != nil {
		return matter.FormRendered{}, err
	}
	// Read the data record and the template before the receipted write: the merge is
	// deterministic, so every rejection is observable without storing anything.
	var record matter.FormDataRecord
	var template matter.FormTemplate
	var content []byte
	var superseded bool
	var workspaceID matter.WorkspaceID
	werr := s.w.execute(ctx, cmd.ActorID, cmd.MatterID, "RENDER_FORM", policy.DecideCreateRequirement, func(env *workEnv) error {
		t, err := matterFormTx(env)
		if err != nil {
			return err
		}
		record, err = t.LoadFormDataRecord(ctx, env.header.MatterID, matter.FormChangeLegalRep)
		if err != nil {
			return err
		}
		workspaceID = env.header.WorkspaceID
		return nil
	})
	if werr != nil {
		return matter.FormRendered{}, werr
	}
	werr = s.store.ExecuteWorkspace(ctx, workspaceID, func(tx port.WorkspaceTx) error {
		if d := policy.DecideWorkspaceRead(workspaceReadAccess(tx, ctx, actor)); !d.Allowed {
			return port.ErrNotFound
		}
		snap, ok := tx.(port.FormTemplateSnapshot)
		if !ok {
			return fmt.Errorf("workspace transaction does not support form templates")
		}
		template, content, err = snap.GetFormTemplateContent(ctx, workspaceID, matter.FormTemplateID(cmd.TemplateID))
		if err != nil {
			return err
		}
		rows, lerr := snap.ListFormTemplates(ctx, workspaceID)
		if lerr != nil {
			return lerr
		}
		for _, row := range rows {
			if row.FormCode == template.FormCode && row.CreatedAt.After(template.CreatedAt) {
				superseded = true
				break
			}
		}
		return nil
	})
	if werr != nil {
		return matter.FormRendered{}, werr
	}
	if template.FormCode != record.FormCode {
		return matter.FormRendered{}, rejected("form-code-mismatch", "the template belongs to a different form family than the matter's data record")
	}
	merged, _, err := fillDocx(content, record.Fields)
	if err != nil {
		return matter.FormRendered{}, err
	}
	if len(merged) > formRenderMaxBytes {
		return matter.FormRendered{}, rejected("too-large", "the merged form exceeds the accepted size")
	}
	mid, err := matter.NewMatterID(cmd.MatterID)
	if err != nil {
		return matter.FormRendered{}, err
	}
	ref, err := s.objects.Put(ctx, mid, bytes.NewReader(merged), formRenderMaxBytes)
	if err != nil {
		return matter.FormRendered{}, fmt.Errorf("store merged form: %w", err)
	}
	bound := sha256.Sum256([]byte(string(hash) + "|" + ref.SHA256))
	reqHash, err := matter.NewRequestHash(hex.EncodeToString(bound[:]))
	if err != nil {
		return matter.FormRendered{}, err
	}
	var out matter.FormRendered
	werr = s.w.execute(ctx, cmd.ActorID, cmd.MatterID, "RENDER_FORM", policy.DecideCreateRequirement, func(env *workEnv) error {
		ev, err := evTx(env)
		if err != nil {
			return err
		}
		created, err := s.w.createdReceipt(ctx, env, actor, key, reqHash, func() (matter.CreatedResult, error) {
			docID := matter.DocumentID(env.ids.NewRecordID())
			name, err := formDocumentName(template.Title)
			if err != nil {
				return matter.CreatedResult{}, err
			}
			d := matter.Document{ID: docID, MatterID: env.header.MatterID, Name: name, Revision: 1}
			if err := ev.InsertDocument(ctx, d); err != nil {
				return matter.CreatedResult{}, err
			}
			v := matter.DocumentVersion{
				ID: matter.VersionID(env.ids.NewRecordID()), MatterID: env.header.MatterID,
				DocumentID: docID, No: 1, Filename: template.Filename, MediaType: template.MediaType,
				SHA256: ref.SHA256, SizeBytes: ref.Size, UploadedBy: env.actor, UploadedAt: env.tCmd,
			}
			if err := ev.InsertVersion(ctx, v); err != nil {
				return matter.CreatedResult{}, err
			}
			seq, err := env.emit(ctx, "form.rendered", "DOCUMENT", docID.String(), "", nil,
				map[string]any{"template": template.ID.String(), "templateSHA256": template.SHA256, "formCode": string(record.FormCode)}, nil)
			if err != nil {
				return matter.CreatedResult{}, err
			}
			out = matter.FormRendered{DocumentID: docID.String(), VersionID: v.ID.String(), Filename: template.Filename, Seq: seq, Superseded: superseded}
			return matter.CreatedResult{Kind: "FORM", ID: docID.String(), Seq: seq}, nil
		})
		if err != nil {
			return err
		}
		if created.Replayed {
			// A stored snapshot carries only the document id; reload the document and its first
			// version so a replay answers exactly like the first run.
			g, gerr := env.g.LoadGraph(ctx)
			if gerr != nil {
				return gerr
			}
			doc, ok := findDocument(g.Evidence, created.ID)
			if !ok {
				return port.ErrNotFound
			}
			var version matter.DocumentVersion
			found := false
			for _, v := range g.Evidence.Versions {
				if v.DocumentID == doc.ID && (!found || v.No < version.No) {
					version, found = v, true
				}
			}
			if !found {
				return port.ErrNotFound
			}
			out = matter.FormRendered{DocumentID: doc.ID.String(), VersionID: version.ID.String(), Filename: version.Filename, Seq: created.Seq, Replayed: true, Superseded: superseded}
		}
		return nil
	})
	if werr != nil {
		return matter.FormRendered{}, werr
	}
	return out, nil
}

// formDocumentName derives the generated document name from the template title.
func formDocumentName(title string) (string, error) {
	name := "Form: " + title
	if l := utf8.RuneCountInString(name); l > formNameMaxLength {
		name = string([]rune(name)[:formNameMaxLength])
	}
	return matter.NewDisplayName(name, "name")
}
