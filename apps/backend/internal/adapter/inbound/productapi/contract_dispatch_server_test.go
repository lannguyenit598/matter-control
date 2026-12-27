package productapi

import (
	"strings"
	"testing"

	"leonx.me/matter-control/internal/core/domain/matter"
)

func testDispatchHTTP(t *testing.T, e *env, base, doc, v string, get func() resp, post func(string, string, string, int), scenario string) {
	t.Helper()
	up := uploadContract(t, e, base, doc, "<del><delText>Signing</delText></del><ins><t>Handover</t></ins>")
	e.expect(up, 201, "")
	after := up.json()["id"].(string)
	issue := get().json()["issues"].([]any)[0].(map[string]any)["id"].(string)
	inspect := `{"files":[{"before":"` + v + `","after":"` + after + `","editor":"` + e.bob + `"}]}`
	post("bob", "inspect", inspect, 201)
	report := `{"rendered":true,"locations":[{"issueId":"` + issue + `","version":"` + v + `","reference":"Clause 5","passed":true}],"changes":[{"file":"` + after + `","paragraph":"word/document.xml#1","issueId":"` + issue + `"}]}`
	post("bob", "verify", report, 403)
	path := base + "legal-assignments/" + get().json()["id"].(string)
	stale := key()
	stale["If-Match"] = get().Header().Get("ETag")
	post("bob", "inspect", inspect, 201)
	e.expect(e.do("POST", path+"/verify", "t-alice", stale, report), 412, "")
	failed := strings.Replace(report, `"passed":true`, `"passed":false`, 1)
	failed = strings.Replace(failed, `"rendered":true`, `"rendered":true,"reason":"Unresolved date"`, 1)
	post("alice", "verify", failed, 201)
	post("bob", "inspect", inspect, 201)
	post("alice", "verify", failed, 409)
	escalation := strings.Replace(failed, `"reason":`, `"escalationOwner":"`+e.bob+`","dueDate":"2027-01-02","reason":`, 1)
	post("alice", "verify", escalation, 201)
	failedHistory := get().json()["history"].([]any)
	if failedHistory[len(failedHistory)-1].(map[string]any)["check"].(map[string]any)["failures"] != float64(2) {
		t.Fatal("lost earlier failed check")
	}
	post("bob", "inspect", inspect, 201)
	post("alice", "verify", report, 201)
	pkg := `{"purpose":"Negotiation","recipients":["b@example.test"],"files":["` + after + `"]`
	post("bob", "preflight", pkg+`,"summary":"handover","names":true,"visual":true,"annexes":true}`, 201)
	post("bob", "approve-dispatch", pkg+"}", 403)
	post("alice", "approve-dispatch", pkg+"}", 201)
	history := get().json()["history"].([]any)
	approval := history[len(history)-1].(map[string]any)
	sent := pkg + `,"channel":"Email","reason":"Synthetic reference","sentAt":"` + approval["at"].(string) + `"}`
	post("alice", "sent", strings.Replace(sent, approval["at"].(string), "2026-10-24T00:00:00Z", 1), 409)
	post("alice", "sent", strings.Replace(sent, "Email", "", 1), 409)
	post("alice", "sent", strings.Replace(sent, "b@example", "c@example", 1), 409)
	headers := key()
	headers["If-Match"] = get().Header().Get("ETag")
	if scenario == "discrepancy" {
		m := strings.TrimSuffix(strings.TrimPrefix(base, "/api/v1/matters/"), "/")
		e.world.SetMatterMembership(matter.MatterID(m), matter.ActorID(e.alice), matter.MatterRoleEditor, matter.StatusActive)
		post("bob", "sent", sent, 409)
		post("bob", "discrepancy", strings.Replace(sent, "b@example", "c@example", 1), 201)
		rows := get().json()["history"].([]any)
		last := rows[len(rows)-1].(map[string]any)
		if last["operation"] != "discrepancy" || last["dispatch"].(map[string]any)["approvalRevision"] != float64(0) {
			t.Fatal("discrepancy counted as authorized")
		}
		return
	}
	path += "/sent"
	send := func() resp { return e.do("POST", path, "t-alice", headers, sent) }
	e.expect(send(), 201, "")
	replay := send()
	e.expect(replay, 201, "")
	if replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("send replay")
	}
	history = get().json()["history"].([]any)
	d := history[len(history)-1].(map[string]any)["dispatch"].(map[string]any)
	if d["channel"] != "Email" || d["approvalRevision"] != approval["revision"] {
		t.Fatal("missing approved envelope")
	}
	post("alice", "sent", sent, 409)
}
