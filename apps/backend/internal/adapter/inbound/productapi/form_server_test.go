package productapi

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// MC-ZCODE-FORM-AUTOMATION-20261111 HTTP tests: the template registry, the form-data CAS
// (F-BE-01 regression: the If-Match copied verbatim from the GET body etag must succeed) and
// the create receipt contract (F-FE-01 pin: {id, kind, seq}).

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

func formEnv(t *testing.T) (*env, string, string) {
	t.Helper()
	e := newEnv(t)
	ws := e.do("POST", "/api/v1/workspaces", "t-alice", key(), `{"name":"Acme"}`)
	e.expect(ws, 201, "")
	wsID, wsTag := ws.json()["id"].(string), ws.Header().Get("ETag")
	created := e.do("POST", "/api/v1/workspaces/"+wsID+"/matters", "t-alice",
		withKey(uuid.Must(uuid.NewV7()).String(), map[string]string{"If-Match": wsTag}), `{"title":"Atlas"}`)
	e.expect(created, 201, "")
	return e, wsID, created.json()["id"].(string)
}

func registerFormTemplate(t *testing.T, e *env, wsID, filename, body string, hdr map[string]string) resp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%s/form-templates?formCode=CHANGE_LEGAL_REP&title=%s&instrument=%s",
		wsID, "Phụ-lục-I", "TT-68")
	return e.do("POST", path, "t-alice", hdr, string(formTemplateZip(t, body))) //nolint:bodyclose // recorder
}

func TestFormTemplateRegistryEndpoints(t *testing.T) {
	e, wsID, _ := formEnv(t)

	// Missing filename and non-.docx files are named rejections before anything is stored.
	if r := e.do("POST", "/api/v1/workspaces/"+wsID+"/form-templates?formCode=CHANGE_LEGAL_REP&title=T", "t-alice", key(), "x"); true {
		e.expect(r, 409, "urn:mc:rejected")
	}
	k := uuid.Must(uuid.NewV7()).String()
	r := e.do("POST", "/api/v1/workspaces/"+wsID+"/form-templates?formCode=CHANGE_LEGAL_REP&title=T&instrument=I", "t-alice",
		withKey(k, map[string]string{"X-Filename": "tai-lieu.pdf"}), "not a zip")
	e.expect(r, 409, "urn:mc:rejected")

	// A stranger is hidden (validation runs first; a well-formed upload from a non-member 404s).
	bobUp := e.do("POST", "/api/v1/workspaces/"+wsID+"/form-templates?formCode=CHANGE_LEGAL_REP&title=T&instrument=I", "t-bob",
		withKey(uuid.Must(uuid.NewV7()).String(), map[string]string{"X-Filename": "phu-luc-i.docx"}), string(formTemplateZip(t, "{{TEN_CONG_TY}}")))
	e.expect(bobUp, 404, "urn:mc:not-found")

	// The OWNER registers the official file as a raw body; the answer is the registry row.
	k = uuid.Must(uuid.NewV7()).String()
	up := registerFormTemplate(t, e, wsID, "phu-luc-i.docx", "QĐ: {{TEN_CONG_TY}} — {{SO_NQ}}", withKey(k, map[string]string{"X-Filename": "phu-luc-i.docx"}))
	e.expect(up, 201, "")
	row := up.json()
	tmplID, ok := row["id"].(string)
	if !ok || row["latest"] != true || row["formCode"] != "CHANGE_LEGAL_REP" {
		t.Fatalf("registry row: %v", row)
	}
	if got := row["requiredFields"].([]any); len(got) != 2 {
		t.Fatalf("scanned tokens: %v", got)
	}

	// Replay is byte-stable and flagged; the first registration is not a replay.
	if up.Header().Get("Idempotent-Replayed") != "" {
		t.Fatalf("the first registration must not carry the replay flag")
	}
	replay := registerFormTemplate(t, e, wsID, "phu-luc-i.docx", "QĐ: {{TEN_CONG_TY}} — {{SO_NQ}}", withKey(k, map[string]string{"X-Filename": "phu-luc-i.docx"}))
	e.expect(replay, 201, "")
	if replay.Header().Get("Idempotent-Replayed") != "true" || replay.Body.String() != up.Body.String() {
		t.Fatalf("replay must be byte-stable:\nfirst=%s\nreplay=%s", up.Body.String(), replay.Body.String())
	}

	list := e.do("GET", "/api/v1/workspaces/"+wsID+"/form-templates", "t-alice", nil, "")
	e.expect(list, 200, "")
	if items := list.json()["items"].([]any); len(items) != 1 {
		t.Fatalf("registry list: %v", list.json())
	}

	content := e.do("GET", "/api/v1/workspaces/"+wsID+"/form-templates/"+tmplID+"/content", "t-alice", nil, "")
	e.expect(content, 200, "")
	if cd := content.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
		t.Fatalf("content disposition: %q", cd)
	}
	if content.Header().Get("MC-Content-SHA256") == "" {
		t.Fatalf("content sha256 header missing")
	}
}

func TestFormDataCreateAndCASPatch(t *testing.T) {
	e, wsID, matterID := formEnv(t)
	up := registerFormTemplate(t, e, wsID, "phu-luc-i.docx", "QĐ: {{TEN_CONG_TY}}", withKey(uuid.Must(uuid.NewV7()).String(), map[string]string{"X-Filename": "phu-luc-i.docx"}))
	e.expect(up, 201, "")
	mpath := "/api/v1/matters/" + matterID + "/form-data"

	// Create: the receipt is the house {id, kind, seq} (F-FE-01 pin — no revision in the body).
	k := uuid.Must(uuid.NewV7()).String()
	body := `{"formCode":"CHANGE_LEGAL_REP","fields":{"TEN_CONG_TY":"Công ty TNHH Một"}}`
	created := e.do("POST", mpath, "t-alice", withKey(k, nil), body)
	e.expect(created, 201, "")
	m := created.json()
	for _, f := range []string{"id", "kind", "seq"} {
		if _, ok := m[f]; !ok {
			t.Fatalf("create receipt missing %q: %v", f, m)
		}
	}
	if m["kind"] != "FORM_DATA" || m["revision"] != nil {
		t.Fatalf("create receipt shape: %v", m)
	}
	if loc := created.Header().Get("Location"); loc == "" {
		t.Fatalf("location header missing")
	}
	replay := e.do("POST", mpath, "t-alice", withKey(k, nil), body)
	e.expect(replay, 201, "")
	if replay.Header().Get("Idempotent-Replayed") != "true" || replay.Body.String() != created.Body.String() {
		t.Fatalf("replay must be byte-stable")
	}
	// A second create for the same family is the named rejection the PATCH exists for.
	e.expect(e.do("POST", mpath, "t-alice", key(), body), 409, "urn:mc:rejected")
	// Bob has no matter membership: hidden.
	e.expect(e.do("POST", mpath, "t-bob", key(), body), 404, "urn:mc:not-found")

	get := e.do("GET", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice", nil, "")
	e.expect(get, 200, "")
	record := get.json()
	tag, _ := record["etag"].(string)
	if tag == "" || record["revision"] != float64(1) {
		t.Fatalf("record: %v", record)
	}

	// CAS: absent If-Match -> 428, garbage -> 412, the etag copied verbatim from the GET body
	// -> 200 (F-BE-01 regression: the double hash made every caller 412).
	e.expect(e.do("PATCH", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice", nil, `{"fields":{"TEN_CONG_TY":"Công ty TNHH Hai"}}`), 428, "urn:mc:precondition-required")
	e.expect(e.do("PATCH", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice",
		map[string]string{"If-Match": `"` + strings.Repeat("0", 64) + `"`}, `{"fields":{"TEN_CONG_TY":"Công ty TNHH Hai"}}`), 412, "urn:mc:precondition-failed")
	patched := e.do("PATCH", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice", map[string]string{"If-Match": tag}, `{"fields":{"TEN_CONG_TY":"Công ty TNHH Hai"}}`)
	e.expect(patched, 200, "")
	if patched.json()["revision"] != float64(2) {
		t.Fatalf("patch revision: %v", patched.json())
	}
	// The old tag is stale now; the fresh tag revises again (partial save).
	e.expect(e.do("PATCH", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice", map[string]string{"If-Match": tag}, `{"fields":{"SO_NQ":"12/2026"}}`), 412, "urn:mc:precondition-failed")
	e.expect(e.do("PATCH", mpath+"?formCode=CHANGE_LEGAL_REP", "t-alice",
		map[string]string{"If-Match": patched.json()["etag"].(string)}, `{"fields":{"TEN_CONG_TY":"Công ty TNHH Hai","SO_NQ":"12/2026"}}`), 200, "")

	// Absent form code and an unknown form code are client errors (the GET names the unknown
	// family, the PATCH names the missing query).
	e.expect(e.do("GET", mpath, "t-alice", nil, ""), 409, "urn:mc:rejected")
	e.expect(e.do("PATCH", mpath, "t-alice", map[string]string{"If-Match": tag}, `{"fields":{}}`), 400, "urn:mc:bad-request")
	e.expect(e.do("GET", mpath+"?formCode=KHAC", "t-alice", nil, ""), 409, "urn:mc:rejected")
}

func TestFormRenderEndpoint(t *testing.T) {
	e, wsID, matterID := formEnv(t)
	up := registerFormTemplate(t, e, wsID, "phu-luc-i.docx", "Công ty {{TEN_CONG_TY}} — {{SO_NQ}}", withKey(uuid.Must(uuid.NewV7()).String(), map[string]string{"X-Filename": "phu-luc-i.docx"}))
	e.expect(up, 201, "")
	tmplID := up.json()["id"].(string)
	rpath := "/api/v1/matters/" + matterID + "/form-renders"

	// No data record yet: a plain 404.
	e.expect(e.do("POST", rpath, "t-alice", key(), `{"templateId":"`+tmplID+`"}`), 404, "urn:mc:not-found")

	// Half-filled data: the render is refused by name and stores nothing.
	e.expect(e.do("POST", "/api/v1/matters/"+matterID+"/form-data", "t-alice", key(), `{"formCode":"CHANGE_LEGAL_REP","fields":{"TEN_CONG_TY":"Công ty TNHH Một"}}`), 201, "")
	k := uuid.Must(uuid.NewV7()).String()
	refused := e.do("POST", rpath, "t-alice", withKey(k, nil), `{"templateId":"`+tmplID+`"}`)
	e.expect(refused, 409, "urn:mc:rejected")
	if !strings.Contains(refused.Body.String(), "SO_NQ") {
		t.Fatalf("missing field must be named: %s", refused.Body)
	}

	// Complete the record by CAS, render, replay.
	get := e.do("GET", "/api/v1/matters/"+matterID+"/form-data?formCode=CHANGE_LEGAL_REP", "t-alice", nil, "")
	tag := get.json()["etag"].(string)
	e.expect(e.do("PATCH", "/api/v1/matters/"+matterID+"/form-data?formCode=CHANGE_LEGAL_REP", "t-alice",
		map[string]string{"If-Match": tag}, `{"fields":{"TEN_CONG_TY":"Công ty TNHH Một","SO_NQ":"12/2026"}}`), 200, "")

	rendered := e.do("POST", rpath, "t-alice", withKey(k, nil), `{"templateId":"`+tmplID+`"}`)
	e.expect(rendered, 201, "")
	out := rendered.json()
	if out["documentId"] == nil || out["versionId"] == nil || out["replayed"] != false || out["superseded"] != false {
		t.Fatalf("render: %v", out)
	}
	replay := e.do("POST", rpath, "t-alice", withKey(k, nil), `{"templateId":"`+tmplID+`"}`)
	e.expect(replay, 201, "")
	if replay.json()["replayed"] != true || replay.json()["documentId"] != out["documentId"] {
		t.Fatalf("render replay: %v", replay.json())
	}

	// A newer family row only warns: rendering the older template succeeds, flagged.
	up2 := registerFormTemplate(t, e, wsID, "phu-luc-i-v2.docx", "Công ty {{TEN_CONG_TY}} — {{SO_NQ}} (mới)", withKey(uuid.Must(uuid.NewV7()).String(), map[string]string{"X-Filename": "phu-luc-i-v2.docx"}))
	e.expect(up2, 201, "")
	warned := e.do("POST", rpath, "t-alice", key(), `{"templateId":"`+tmplID+`"}`)
	e.expect(warned, 201, "")
	if warned.json()["superseded"] != true {
		t.Fatalf("superseded flag: %v", warned.json())
	}
}
