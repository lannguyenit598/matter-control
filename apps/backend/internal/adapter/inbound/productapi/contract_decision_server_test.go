package productapi

import (
	"fmt"
	"testing"
)

func testDecisionBatch(t *testing.T, e *env, path string, get func() resp, post func(string, string, string, int), dispatch bool) {
	t.Helper()
	issue := get().json()["issues"].([]any)[0].(map[string]any)
	id := issue["id"].(string)
	post("alice", "compare", `{"rows":[{"kind":"AGREE","issueId":"`+id+`","finding":1,"reason":"Same"}]}`, 201)
	body := fmt.Sprintf(`{"rows":[{"issueId":"%s","issueRevision":%.0f,"choice":"REVISE","locations":["Clause 5"],"terms":"Handover","reason":"Rent","conditions":"None","alternatives":"July"}]}`, id, issue["revision"])
	post("alice", "decide", body, 403)
	h := key()
	h["If-Match"] = get().Header().Get("ETag")
	post("alice", "appoint", `{"gate":"D2","delegate":"`+e.bob+`","reason":"Renew appointment"}`, 201)
	send := func() resp { return e.do("POST", path+"/decide", "t-bob", h, body) }
	e.expect(send(), 412, "")
	h["If-Match"] = get().Header().Get("ETag")
	e.expect(send(), 201, "")
	again := send()
	e.expect(again, 201, "")
	if again.Header().Get("Idempotent-Replayed") != "true" {
		t.Fatal("batch replay")
	}
	if dispatch {
		return
	}
	post("alice", "appoint", `{"gate":"D2","delegate":"","reason":"Withdraw"}`, 201)
	e.expect(send(), 403, "")
}
