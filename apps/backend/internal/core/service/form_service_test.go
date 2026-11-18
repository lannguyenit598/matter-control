package service_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"leonx.me/matter-control/internal/adapter/outbound/repotest/mattercontrol"
	"leonx.me/matter-control/internal/adapter/outbound/system"
	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
	"leonx.me/matter-control/internal/core/service"
)

// MC-ZCODE-FORM-AUTOMATION-20261111 service tests (F-BE-02): the workspace registry, the matter's
// data record and the deterministic render, over the memory store — mirroring the postgres
// adapter semantics the store pins (rows replaced whole; CAS save refuses a stale revision).

var (
	formOwner    = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	formEditor   = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	formViewer   = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	formStranger = matter.ActorID(uuid.Must(uuid.NewV7()).String())
	formWS       = matter.WorkspaceID(uuid.Must(uuid.NewV7()).String())
	formMatter   = matter.MatterID(uuid.Must(uuid.NewV7()).String())
)

// formAnyHash is the empty-sha256 request hash; at the service level the hash only has to be
// well-formed (the wire layer binds the real command fingerprint).
const formAnyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

type formSUT struct {
	svc     *service.Forms
	objects *mattercontrol.MemoryObjects
	store   *mattercontrol.Store
	world   *mattercontrol.MemoryWorld
}

func newFormSUT(t *testing.T) formSUT {
	t.Helper()
	n := 0
	clock := func() time.Time {
		n++
		return time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC).Add(time.Duration(n) * time.Second)
	}
	store := mattercontrol.NewMemoryStore(clock)
	world := mattercontrol.NewMemoryWorld(store)
	for _, a := range []matter.ActorID{formOwner, formEditor, formViewer} {
		world.AddUser(a)
	}
	world.AddWorkspace(formWS)
	world.SetWorkspaceMembership(formWS, formOwner, matter.WorkspaceRoleOwner, matter.StatusActive)
	world.SetWorkspaceMembership(formWS, formEditor, matter.WorkspaceRoleMember, matter.StatusActive)
	world.SetWorkspaceMembership(formWS, formViewer, matter.WorkspaceRoleMember, matter.StatusActive)
	world.AddMatter(formMatter, formWS)
	world.SetMatterMembership(formMatter, formEditor, matter.MatterRoleEditor, matter.StatusActive)
	world.SetMatterMembership(formMatter, formViewer, matter.MatterRoleViewer, matter.StatusActive)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	work := service.NewWorkService(store, system.RecordIDv7{}, logger, matter.KeyAgePolicy{})
	objects := mattercontrol.NewMemoryObjects()
	return formSUT{
		svc:     service.NewFormService(store, work, objects, system.RecordIDv7{}),
		objects: objects, store: store, world: world,
	}
}

// formTemplateZip builds a minimal .docx zip in memory (the package-service test helper lives in
// the internal test file, invisible from service_test).
func formTemplateZip(t *testing.T, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, part := range []struct{ name, body string }{
		{"[Content_Types].xml", "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?><Types/>"},
		{"word/document.xml", "<?xml version=\"1.0\"?><w:document><w:body><w:p><w:r><w:t>" + body + "</w:t></w:r></w:p></w:body></w:document>"},
	} {
		w, err := zw.Create(part.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(part.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertFormRejected(t *testing.T, err error, code string) {
	t.Helper()
	var re *matter.RejectedError
	if !errors.As(err, &re) || re.Code != code {
		t.Fatalf("want rejected %s, got %v", code, err)
	}
}

func newFormKey() string { return uuid.Must(uuid.NewV7()).String() }

func formTemplateCmd(t *testing.T, actor matter.ActorID, key, filename, body string) port.CreateFormTemplateCmd {
	t.Helper()
	return port.CreateFormTemplateCmd{
		ActorID: actor.String(), WorkspaceID: formWS.String(), FormCode: "CHANGE_LEGAL_REP",
		Title: "Phụ lục I: Thay đổi người đại diện", Filename: filename,
		GoverningInstrument: "TT 68/2025", Content: formTemplateZip(t, body),
		IdempotencyKey: key, RequestHash: formAnyHash,
	}
}

func mustTemplate(t *testing.T, s formSUT, actor matter.ActorID, filename, body string) matter.FormTemplate {
	t.Helper()
	tm, err := s.svc.CreateFormTemplate(context.Background(), formTemplateCmd(t, actor, newFormKey(), filename, body))
	if err != nil {
		t.Fatalf("register template: %v", err)
	}
	return tm
}

func dataCmd(actor matter.ActorID, key string, fields map[string]string) port.CreateFormDataCmd {
	return port.CreateFormDataCmd{
		ActorID: actor.String(), MatterID: formMatter.String(), FormCode: "CHANGE_LEGAL_REP",
		Fields: fields, IdempotencyKey: key, RequestHash: formAnyHash,
	}
}

func renderCmd(actor matter.ActorID, key, templateID string) port.RenderFormCmd {
	return port.RenderFormCmd{
		ActorID: actor.String(), MatterID: formMatter.String(), TemplateID: templateID,
		IdempotencyKey: key, RequestHash: formAnyHash,
	}
}

func TestCreateFormTemplateLifecycle(t *testing.T) {
	s := newFormSUT(t)
	ctx := context.Background()

	tm, err := s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, newFormKey(), "phu-luc-i.docx", "QĐ: {{TEN_CONG_TY}}, {{SO_NQ}}"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !tm.Latest || tm.SHA256 == "" || len(tm.RequiredFields) != 2 {
		t.Fatalf("row flags: latest=%v sha=%q fields=%v", tm.Latest, tm.SHA256, tm.RequiredFields)
	}
	var receipted bool
	for _, r := range s.world.Receipts() {
		if r.CreatedSnapshot != nil && r.CreatedSnapshot.ID == tm.ID.String() {
			receipted = true
		}
	}
	if !receipted {
		t.Fatalf("the registration must be receipted")
	}
	if len(s.world.Audits()) == 0 {
		t.Fatalf("no security audit row recorded")
	}

	// Replay: the same key and bytes answer with the same stored row.
	key := newFormKey()
	first, err := s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, key, "phu-luc-i.docx", "Cty {{TEN_CONG_TY}}"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	replayed, err := s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, key, "phu-luc-i.docx", "Cty {{TEN_CONG_TY}}"))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replayed.ID != first.ID || replayed.SHA256 != first.SHA256 || !replayed.Replayed {
		t.Fatalf("replay must answer the stored row, flagged: %v vs %v replayed=%v", replayed.ID, first.ID, replayed.Replayed)
	}

	// The same key with different bytes is a reuse, never a second registration.
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, key, "phu-luc-i.docx", "Khác {{SO_NQ}}")); !errors.Is(err, port.ErrIdempotencyKeyReuse) {
		t.Fatalf("key reuse: %v", err)
	}

	// Authz: only a workspace OWNER registers; a member is denied, a stranger is hidden.
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formEditor, newFormKey(), "a.docx", "{{TEN_CONG_TY}}")); !errors.Is(err, port.ErrForbidden) {
		t.Fatalf("member must be forbidden: %v", err)
	}
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formStranger, newFormKey(), "a.docx", "{{TEN_CONG_TY}}")); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("stranger must be hidden: %v", err)
	}

	// Rejections: no tokens, out-of-family tokens, wrong file kind, empty file.
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, newFormKey(), "plain.docx", "Không có token")); true {
		assertFormRejected(t, err, "no-merge-fields")
	}
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, newFormKey(), "sai.docx", "{{KHONG_BIET}}")); true {
		assertFormRejected(t, err, "unknown-field")
	}
	if _, err = s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, newFormKey(), "tai-lieu.pdf", "{{TEN_CONG_TY}}")); true {
		assertFormRejected(t, err, "invalid-template")
	}
	empty := formTemplateCmd(t, formOwner, newFormKey(), "trong.docx", "{{TEN_CONG_TY}}")
	empty.Content = []byte{}
	if _, err = s.svc.CreateFormTemplate(ctx, empty); true {
		assertFormRejected(t, err, "invalid-template")
	}
}

func TestListFormTemplatesRecomputesLatest(t *testing.T) {
	s := newFormSUT(t)
	ctx := context.Background()

	// Keep t1's key: its late replay is the F-BE-04 regression.
	t1Key := newFormKey()
	t1, err := s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, t1Key, "phu-luc-i.docx", "Cty {{TEN_CONG_TY}}"))
	if err != nil {
		t.Fatalf("create t1: %v", err)
	}
	t2 := mustTemplate(t, s, formOwner, "phu-luc-i-v2.docx", "Cty {{TEN_CONG_TY}} (bổ sung)")

	rows, err := s.svc.ListFormTemplates(ctx, port.ListFormTemplatesQuery{ActorID: formOwner.String(), WorkspaceID: formWS.String()})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(rows) != 2 || rows[0].ID != t2.ID || rows[1].ID != t1.ID {
		t.Fatalf("newest first: %+v", rows)
	}
	if !rows[0].Latest || rows[1].Latest {
		t.Fatalf("latest flag: t2=%v t1=%v", rows[0].Latest, rows[1].Latest)
	}

	// The late replay answers with t1's row recomputed against the current family: Latest stays
	// with t2, never with the replayed older row (F-BE-04).
	late, err := s.svc.CreateFormTemplate(ctx, formTemplateCmd(t, formOwner, t1Key, "phu-luc-i.docx", "Cty {{TEN_CONG_TY}}"))
	if err != nil {
		t.Fatalf("late replay: %v", err)
	}
	if late.ID != t1.ID || late.Latest {
		t.Fatalf("late replay must not claim Latest: id=%v latest=%v", late.ID, late.Latest)
	}

	// FormCode filter and the unknown-code rejection.
	filtered, err := s.svc.ListFormTemplates(ctx, port.ListFormTemplatesQuery{ActorID: formOwner.String(), WorkspaceID: formWS.String(), FormCode: "CHANGE_LEGAL_REP"})
	if err != nil || len(filtered) != 2 {
		t.Fatalf("family filter: %v %v", filtered, err)
	}
	if _, err = s.svc.ListFormTemplates(ctx, port.ListFormTemplatesQuery{ActorID: formOwner.String(), WorkspaceID: formWS.String(), FormCode: "KHAC"}); true {
		assertFormRejected(t, err, "unknown-form-code")
	}
}

func TestFormTemplateContentRoundtrip(t *testing.T) {
	s := newFormSUT(t)
	ctx := context.Background()
	tm := mustTemplate(t, s, formOwner, "phu-luc-i.docx", "Cty {{TEN_CONG_TY}}")

	got, content, err := s.svc.FormTemplateContent(ctx, port.FormTemplateContentQuery{
		ActorID: formEditor.String(), WorkspaceID: formWS.String(), TemplateID: tm.ID.String(),
	})
	if err != nil {
		t.Fatalf("content: %v", err)
	}
	if got.ID != tm.ID || len(content) == 0 {
		t.Fatalf("roundtrip: id=%v bytes=%d", got.ID, len(content))
	}
	// A stranger is hidden; an unknown template id is a plain 404.
	if _, _, err = s.svc.FormTemplateContent(ctx, port.FormTemplateContentQuery{ActorID: formStranger.String(), WorkspaceID: formWS.String(), TemplateID: tm.ID.String()}); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("stranger: %v", err)
	}
	if _, _, err = s.svc.FormTemplateContent(ctx, port.FormTemplateContentQuery{ActorID: formOwner.String(), WorkspaceID: formWS.String(), TemplateID: "ftpl-khong"}); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
}

func TestFormDataLifecycle(t *testing.T) {
	s := newFormSUT(t)
	ctx := context.Background()

	// Absent record: a plain 404, not a rejection.
	if _, err := s.svc.GetFormData(ctx, port.GetFormDataQuery{ActorID: formEditor.String(), MatterID: formMatter.String(), FormCode: "CHANGE_LEGAL_REP"}); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("absent: %v", err)
	}

	// A matter VIEWER cannot create (role denial), a stranger is hidden.
	if _, err := s.svc.CreateFormData(ctx, dataCmd(formViewer, newFormKey(), map[string]string{"TEN_CONG_TY": "A"})); !errors.Is(err, port.ErrForbidden) {
		t.Fatalf("viewer: %v", err)
	}
	if _, err := s.svc.CreateFormData(ctx, dataCmd(formStranger, newFormKey(), map[string]string{"TEN_CONG_TY": "A"})); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("stranger: %v", err)
	}

	fields := map[string]string{"TEN_CONG_TY": "Công ty TNHH Một", "MA_SO_THUE": "0312345678"}
	key := newFormKey()
	res, err := s.svc.CreateFormData(ctx, dataCmd(formEditor, key, fields))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if res.Kind != "FORM_DATA" {
		t.Fatalf("receipt kind: %+v", res)
	}
	replayed, err := s.svc.CreateFormData(ctx, dataCmd(formEditor, key, fields))
	if err != nil || replayed.ID != res.ID {
		t.Fatalf("replay: %+v %v", replayed, err)
	}

	// A second create is the rejection the PATCH path exists for; unknown codes never persist.
	if _, err = s.svc.CreateFormData(ctx, dataCmd(formEditor, newFormKey(), fields)); true {
		assertFormRejected(t, err, "already-exists")
	}
	if _, err = s.svc.CreateFormData(ctx, dataCmd(formEditor, newFormKey(), map[string]string{"KHONG_BIET": "x"})); true {
		assertFormRejected(t, err, "unknown-field")
	}

	r, err := s.svc.GetFormData(ctx, port.GetFormDataQuery{ActorID: formViewer.String(), MatterID: formMatter.String(), FormCode: "CHANGE_LEGAL_REP"})
	if err != nil || r.Revision != 1 {
		t.Fatalf("read: %+v %v", r, err)
	}

	// CAS revise: 1→2 lands, a stale expected revision is the precondition failure.
	updated, err := s.svc.PatchFormData(ctx, port.PatchFormDataCmd{
		ActorID: formEditor.String(), MatterID: formMatter.String(), RecordID: r.ID.String(),
		Fields: map[string]string{"TEN_CONG_TY": "Công ty TNHH Hai"}, ExpectedRevision: 1,
	})
	if err != nil || updated.Revision != 2 {
		t.Fatalf("patch: %+v %v", updated, err)
	}
	if _, err = s.svc.PatchFormData(ctx, port.PatchFormDataCmd{
		ActorID: formEditor.String(), MatterID: formMatter.String(), RecordID: r.ID.String(),
		Fields: map[string]string{"TEN_CONG_TY": "Stale"}, ExpectedRevision: 1,
	}); !errors.Is(err, port.ErrPreconditionFailed) {
		t.Fatalf("stale CAS: %v", err)
	}
	// Partial saves are legal: the fields map is replaced whole, completeness is the render's gate.
	if _, err = s.svc.PatchFormData(ctx, port.PatchFormDataCmd{
		ActorID: formEditor.String(), MatterID: formMatter.String(), RecordID: r.ID.String(),
		Fields: map[string]string{"SO_NQ": "12/2026"}, ExpectedRevision: 2,
	}); err != nil {
		t.Fatalf("partial save: %v", err)
	}

	// F-BE-03: a transient load failure aborts the create instead of looking like absence.
	s.store.FailAt = "form_data_load"
	if _, err = s.svc.CreateFormData(ctx, dataCmd(formEditor, newFormKey(), fields)); err == nil || errors.Is(err, port.ErrNotFound) {
		t.Fatalf("transient load error must abort, got %v", err)
	}
	s.store.FailAt = ""
	if _, err = s.svc.GetFormData(ctx, port.GetFormDataQuery{ActorID: formEditor.String(), MatterID: formMatter.String(), FormCode: "CHANGE_LEGAL_REP"}); err != nil {
		t.Fatalf("record intact after aborted create: %v", err)
	}
}

func TestRenderFormLifecycle(t *testing.T) {
	s := newFormSUT(t)
	ctx := context.Background()
	tmpl := mustTemplate(t, s, formOwner, "phu-luc-i.docx", "Công ty {{TEN_CONG_TY}} — {{SO_NQ}}")

	// Rendering without the data record is a plain 404.
	if _, err := s.svc.RenderForm(ctx, renderCmd(formEditor, newFormKey(), tmpl.ID.String())); !errors.Is(err, port.ErrNotFound) {
		t.Fatalf("no record: %v", err)
	}
	if _, err := s.svc.CreateFormData(ctx, dataCmd(formEditor, newFormKey(), map[string]string{"TEN_CONG_TY": "Công ty TNHH Một"})); err != nil {
		t.Fatalf("data: %v", err)
	}

	// A half-filled record is refused by name and stores nothing.
	objectsBefore := s.objects.Count()
	if _, err := s.svc.RenderForm(ctx, renderCmd(formEditor, newFormKey(), tmpl.ID.String())); true {
		assertFormRejected(t, err, "missing-fields")
	}
	if s.objects.Count() != objectsBefore {
		t.Fatalf("a refused render must store nothing")
	}

	// Fill the missing value through the CAS revise, then render.
	record, err := s.svc.GetFormData(ctx, port.GetFormDataQuery{ActorID: formEditor.String(), MatterID: formMatter.String(), FormCode: "CHANGE_LEGAL_REP"})
	if err != nil {
		t.Fatalf("load record: %v", err)
	}
	if _, err = s.svc.PatchFormData(ctx, port.PatchFormDataCmd{
		ActorID: formEditor.String(), MatterID: formMatter.String(), RecordID: record.ID.String(),
		Fields: map[string]string{"TEN_CONG_TY": "Công ty TNHH Một", "SO_NQ": "12/2026"}, ExpectedRevision: 1,
	}); err != nil {
		t.Fatalf("revise: %v", err)
	}

	key := newFormKey()
	out, err := s.svc.RenderForm(ctx, renderCmd(formEditor, key, tmpl.ID.String()))
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if out.DocumentID == "" || out.VersionID == "" || out.Superseded {
		t.Fatalf("render outcome: %+v", out)
	}
	if s.objects.Count() != objectsBefore+1 {
		t.Fatalf("merged bytes must be stored once")
	}
	replayed, err := s.svc.RenderForm(ctx, renderCmd(formEditor, key, tmpl.ID.String()))
	if err != nil || !replayed.Replayed || replayed.DocumentID != out.DocumentID {
		t.Fatalf("replay: %+v %v", replayed, err)
	}

	// A newer family row only warns: the older template still renders, flagged superseded.
	mustTemplate(t, s, formOwner, "phu-luc-i-v2.docx", "Công ty {{TEN_CONG_TY}} — {{SO_NQ}} (mới)")
	superseded, err := s.svc.RenderForm(ctx, renderCmd(formEditor, newFormKey(), tmpl.ID.String()))
	if err != nil || !superseded.Superseded {
		t.Fatalf("superseded: %+v %v", superseded, err)
	}
}
