package productapi

import (
	"strings"
	"testing"
)

func testIssueCommands(t *testing.T, v string, get func() resp, post func(string, string, string, int)) {
	t.Helper()
	body := `{"number":"2.1","class":"A","cluster":"Rent","step":"Handover","evidence":"Minutes","question":"Start?","consequence":"Early rent","treatment":"Redraft","desired":"handover","minimum":"July","alternative":"rent free","locations":[{"version":"` + v + `","reference":"Clause 5"}],"source":{"role":"PRIMARY","level":"S1","citation":"Synthetic","provision":"5","access":"Library","accessDate":"2026-01-01","applicability":"Yes","transition":"None","confidence":"High"},"escalation":{"number":"2.1a","kind":"MANAGEMENT","text":"Raise?","recipient":"Manager","dueDate":"2026-11-01","impact":"Rent"}}`
	post("bob", "issue", strings.Replace(body, "S1", "S2", 1), 409)
	post("bob", "issue", body, 201)
	read := func() map[string]any { return get().json()["issues"].([]any)[0].(map[string]any) }
	id := read()["id"].(string)
	post("bob", "confirm-source", `{"id":"`+id+`"}`, 201)
	if read()["blocked"] != true || read()["confirmedBy"] == "" {
		t.Fatal("pending escalation")
	}
	post("alice", "answer", `{"id":"`+id+`","answer":"Yes"}`, 201)
	if read()["blocked"] != false || read()["answeredBy"] == "" {
		t.Fatal("attribution")
	}
}
