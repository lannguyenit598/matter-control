package productapi

import (
	"fmt"
	"strings"
	"testing"

	"leonx.me/matter-control/internal/core/domain/matter"
)

func TestAssignmentSplitIsAtomic(t *testing.T) {
	e := newEnv(t)
	m := workFixture(t, e)
	base := "/api/v1/matters/" + m + "/"
	rec := e.do("POST", base+"intake", "t-alice", key(), `{"title":"Lease","receivedAt":"2026-06-01T00:00:00Z"}`)
	e.expect(rec, 201, "")
	path := base + "intake/" + rec.json()["id"].(string)
	tag := e.do("GET", path, "t-alice", nil, "").Header().Get("ETag")
	headers := key()
	headers["If-Match"] = tag
	body := fmt.Sprintf(`{"assignments":[{"title":"Lease review","owner":"%s","dueAt":"2027-01-01T00:00:00Z"},{"title":"Follow up","owner":"%s","dueAt":"2027-01-02T00:00:00Z"}]}`, e.alice, e.alice)
	e.expect(e.do("POST", path+"/assignments", "t-alice", headers, body), 404, "")
	e.pilot = m
	split := e.do("POST", path+"/assignments", "t-alice", headers, body)
	e.expect(split, 201, "")
	replay := e.do("POST", path+"/assignments", "t-alice", headers, body)
	e.expect(replay, 201, "")
	if replay.Header().Get("Idempotent-Replayed") != "true" || replay.json()["id"] != split.json()["id"] {
		t.Fatal("split replay")
	}
	e.expect(e.do("POST", path+"/conversion", "t-alice", key(), `{"kind":"ACTION","title":"Again","outcome":"done"}`), 409, "urn:mc:rejected")
	list := e.do("GET", base+"legal-assignments", "t-alice", nil, "")
	e.expect(list, 200, "")
	if len(list.json()["items"].([]any)) != 2 {
		t.Fatal("expected two assignments")
	}
}

func TestAssignmentD1Authority(t *testing.T) { assignmentHTTP(t, "authority") }
func TestAssignmentDiscrepancy(t *testing.T) { assignmentHTTP(t, "discrepancy") }
func TestAssignmentDispatch(t *testing.T)    { assignmentHTTP(t, "sent") }
func assignmentHTTP(t *testing.T, scenario string) {
	dispatch := scenario != "authority"
	e := newEnvSized(t, 1<<20)
	m, _ := proofFixture(t, e)
	e.pilot = m
	base := "/api/v1/matters/" + m + "/"
	doc := e.do("POST", base+"documents", "t-alice", key(), `{"name":"Lease"}`).json()["id"].(string)
	up := uploadContract(t, e, base, doc, "<t>Signing</t>")
	e.expect(up, 201, "")
	v := up.json()["id"].(string)
	rec := e.do("POST", base+"intake", "t-alice", key(), `{"title":"Lease","receivedAt":"2026-06-01T00:00:00Z","attachments":["`+v+`"]}`)
	e.expect(rec, 201, "")
	intake := e.do("GET", base+"intake", "t-alice", nil, "").json()["items"].([]any)[0].(map[string]any)
	h := key()
	h["If-Match"] = intake["etag"].(string)
	splitPath := base + "intake/" + rec.json()["id"].(string) + "/assignments"
	body := `{"assignments":[{"title":"Lease","owner":"` + e.bob + `","dueAt":"2027-01-01T00:00:00Z"}]}`
	e.expect(e.do("POST", splitPath, "t-bob", h, body), 201, "")
	e.expect(e.do("POST", splitPath, "t-bob", h, strings.Replace(body, "Lease", "Other", 1)), 422, "")
	base += "legal-assignments"
	e.expect(e.do("GET", base, "t-carol", nil, ""), 403, "")
	row := e.do("GET", base, "t-bob", nil, "").json()["items"].([]any)[0].(map[string]any)
	path := base + "/" + row["id"].(string)
	get := func() resp { return e.do("GET", path, "t-alice", nil, "") }
	post := func(who, op, b string, status int) {
		t.Helper()
		headers := key()
		headers["If-Match"] = get().Header().Get("ETag")
		e.expect(e.do("POST", path+"/"+op, "t-"+who, headers, b), status, "")
	}
	appointment := `{"gate":"D1","delegate":"` + e.bob + `","reason":"review"}`
	post("bob", "appoint", appointment, 403)
	post("alice", "appoint", appointment, 201)
	post("alice", "appoint", strings.Replace(appointment, "D1", "D2", 1), 201)
	post("bob", "approve", "{}", 409)
	brief := `{"original":"` + v + `","main":"` + v + `","purpose":"Review","recipient":"Client","side":"Tenant","tierReason":"Standard","questions":"When?","referenceDate":"2026-06-01","exclusions":"Tax","deliverables":"Draft by A, reviewed by B on Friday","companyPermission":"UNKNOWN","nda":"UNKNOWN","neutral":true,"known":[{"text":"Lease","source":"Intake","confirmed":true}]}`
	post("alice", "brief", brief, 201)
	post("alice", "approve", "{}", 403)
	post("bob", "approve", "{}", 201)
	if get().json()["approved"] != true {
		t.Fatal("missing approval")
	}
	testIssueCommands(t, v, get, post)
	testReviewIsolation(t, e, m, v, get, post)
	testDecisionBatch(t, e, path, get, post, dispatch)
	if dispatch {
		testDispatchHTTP(t, e, strings.TrimSuffix(base, "legal-assignments"), doc, v, get, post, scenario)
		return
	}
	post("alice", "brief", strings.Replace(brief, "2026-06-01", "2026-06-02", 1), 201)
	post("bob", "approve", "{}", 201)
	affected := get().json()["issues"].([]any)[0].(map[string]any)
	if affected["blocked"] != true || affected["confirmedBy"] == "" {
		t.Fatal("new reference date must invalidate reliance and retain historical attribution")
	}
	post("bob", "confirm-source", `{"id":"`+affected["id"].(string)+`"}`, 409)
	post("alice", "brief", strings.Replace(brief, "Tenant", "Landlord", 1), 201)
	if get().json()["approved"] != false {
		t.Fatal("stale approval")
	}
	post("bob", "approve", "{}", 201)
	e.world.SetMatterMembership(matter.MatterID(m), matter.ActorID(e.bob), matter.MatterRoleEditor, matter.StatusRevoked)
	if get().json()["approved"] != false {
		t.Fatal("revoked authority")
	}
	e.pilot = ""
	e.expect(get(), 200, "")
	post("alice", "appoint", appointment, 404)
}
