package productapi

import (
	"testing"

	"github.com/google/uuid"
)

// MC-ZCODE-METRICS-20261117 HTTP tests: the explicit-window discipline, the problem mapping
// and the authorization (a non-member is uniformly hidden).

func TestWorkspaceMetricsEndpoint(t *testing.T) {
	e := newEnv(t)
	ws := e.do("POST", "/api/v1/workspaces", "t-alice", key(), `{"name":"Acme"}`)
	e.expect(ws, 201, "")
	wsID := ws.json()["id"].(string)
	path := "/api/v1/workspaces/" + wsID + "/metrics?from=2026-11-01T00:00:00Z&until=2026-11-30T00:00:00Z"

	// Any active workspace member reads the zero counters over a well-formed window.
	r := e.do("GET", path, "t-alice", nil, "")
	e.expect(r, 200, "")
	m := r.json()
	for _, f := range []string{"verifiedCriteria", "actionsCompleted", "requirementsVerified", "filingOutcomes", "eventActivity"} {
		if _, ok := m[f]; !ok {
			t.Fatalf("metrics body missing %q: %v", f, m)
		}
	}
	if m["from"] != "2026-11-01T00:00:00Z" || m["until"] != "2026-11-30T00:00:00Z" {
		t.Fatalf("window echo: %v", m)
	}
	// A member without the workspace (bob) is uniformly hidden.
	e.expect(e.do("GET", path, "t-bob", nil, ""), 404, "urn:mc:not-found")

	// The window is explicit and validated before the read.
	e.expect(e.do("GET", "/api/v1/workspaces/"+wsID+"/metrics", "t-alice", nil, ""), 400, "urn:mc:bad-request")
	e.expect(e.do("GET", "/api/v1/workspaces/"+wsID+"/metrics?from=soon&until=2026-11-30T00:00:00Z", "t-alice", nil, ""), 400, "urn:mc:bad-request")
	e.expect(e.do("GET", "/api/v1/workspaces/"+wsID+"/metrics?from=2026-11-30T00:00:00Z&until=2026-11-01T00:00:00Z", "t-alice", nil, ""), 400, "urn:mc:bad-request")
	// The aggregation window is bounded: over 366 days is a client error.
	e.expect(e.do("GET", "/api/v1/workspaces/"+wsID+"/metrics?from=2024-01-01T00:00:00Z&until=2026-11-30T00:00:00Z", "t-alice", nil, ""), 400, "urn:mc:bad-request")
	e.expect(e.do("GET", "/api/v1/workspaces/"+uuid.NewString()+"/metrics?from=2026-11-01T00:00:00Z&until=2026-11-30T00:00:00Z", "t-alice", nil, ""), 404, "urn:mc:not-found")
}
