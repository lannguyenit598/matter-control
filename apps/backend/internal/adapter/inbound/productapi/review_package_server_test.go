package productapi

import (
	"strings"
	"testing"

	"leonx.me/matter-control/internal/core/domain/matter"
)

func testReviewIsolation(t *testing.T, e *env, m, v string, get func() resp, post func(string, string, string, int)) {
	t.Helper()
	base := "/api/v1/matters/" + m
	ws := e.do("GET", base, "t-alice", nil, "").json()["workspaceId"].(string)
	set := func(status matter.MembershipStatus) {
		e.world.SetWorkspaceMembership(matter.WorkspaceID(ws), matter.ActorID(e.reviewer), matter.WorkspaceRoleMember, status)
	}
	set(matter.StatusActive)
	grant := func(id string) string {
		return `{"reviewer":"` + id + `","reason":"Independent review","neutral":true,"independent":true}`
	}
	post("alice", "grant", grant(e.bob), 409)
	post("bob", "grant", grant(e.reviewer), 403)
	post("alice", "grant", grant(e.reviewer), 201)
	path := func() string {
		return "/api/v1/review-packages/" + get().json()["review"].(map[string]any)["id"].(string)
	}
	first := path()
	read := func(url string) resp { return e.do("GET", url, "t-reviewer", nil, "") }
	for _, url := range []string{base, base + "/legal-assignments", base + "/intake", base + "/documents", base + "/events", base + "/work-items", base + "/members", base + "/export?format=csv"} {
		e.expect(read(url), 404, "")
	}
	e.expect(e.do("GET", first, "t-bob", nil, ""), 404, "")
	search := e.do("POST", "/api/v1/search", "t-reviewer", nil, `{"q":"Atlas","epoch":"epoch"}`)
	notifications := read("/api/v1/me/notifications")
	for _, result := range []resp{search, notifications} {
		e.expect(result, 200, "")
		if strings.Contains(result.Body.String(), m) || strings.Contains(result.Body.String(), "Lease") || strings.Contains(result.Body.String(), "Atlas") {
			t.Fatal("general Matter context leaked")
		}
	}
	if notifications.json()["page"].(map[string]any)["total"] != float64(0) {
		t.Fatal("review package affected general notification count")
	}
	e.expect(read(first+"/files/"+e.alice), 404, "")
	r := read(first)
	e.expect(r, 200, "")
	if strings.Contains(r.Body.String(), "Earlier") || strings.Contains(r.Body.String(), m) || strings.Contains(r.Body.String(), e.bob) {
		t.Fatal("private context disclosed")
	}
	file := first + "/files/" + v
	e.expect(read(file), 200, "")
	set(matter.StatusRevoked)
	e.expect(read(file), 404, "")
	e.expect(read(first), 404, "")
	set(matter.StatusActive)
	e.expect(read(first), 404, "")
	post("alice", "grant", grant(e.reviewer), 201)
	next := path()
	h := key()
	h["If-Match"] = read(next).Header().Get("ETag")
	body := `{"independent":true,"findings":[{"location":"Clause 5","position":"Review rent","reason":"Handover"}]}`
	e.expect(e.do("POST", next+"/submit", "t-reviewer", h, body), 201, "")
	e.expect(read(next), 404, "")
	e.expect(e.do("POST", next+"/submit", "t-reviewer", h, body), 404, "")
}
