package service

import (
	"testing"

	"leonx.me/matter-control/internal/core/domain/matter"
)

func TestAssignmentApprovalInvalidation(t *testing.T) {
	var a matter.LegalAssignment
	a.Apply(matter.AssignmentRevision{Operation: "brief", Revision: 2})
	a.Apply(matter.AssignmentRevision{Operation: "appoint", Revision: 3, Appointment: matter.Appointment{Gate: "D1"}})
	a.Apply(matter.AssignmentRevision{Operation: "approve", Revision: 4, BriefRevision: 2, AppointmentRevision: 3})
	if !a.D1Approved {
		t.Fatal("expected approval")
	}
	for _, op := range []string{"plan", "brief", "appoint"} {
		b := a
		b.Apply(matter.AssignmentRevision{Operation: op, Revision: 5, Appointment: matter.Appointment{Gate: "D1"}})
		if b.D1Approved || b.Approval.Revision != 4 {
			t.Fatal("stale approval or lost history", op)
		}
	}
}
func TestAssignmentDocumentRoles(t *testing.T) {
	docs := map[string]string{"v1": "lease", "v2": "lease", "v3": "other"}
	b := matter.NeutralBrief{Original: "v1", Main: "v2", Annexes: []string{"v3"}}
	if !validFileRoles(b, docs, []string{"v1"}, "") {
		t.Fatal("pinned versions refused")
	}
	if validFileRoles(b, docs, nil, "") || validFileRoles(b, docs, []string{"v1"}, "v2") {
		t.Fatal("invalid original")
	}
	b.Annexes = []string{"v1"}
	if validFileRoles(b, docs, []string{"v1"}, "") {
		t.Fatal("duplicate main document")
	}
}
