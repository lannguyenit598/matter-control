package matter

import (
	"testing"
	"time"
)

func TestAssignmentPlan(t *testing.T) {
	p := AssignmentPlan{Title: "Lease", Owner: "018e8846-caee-7c9a-90ce-9a07251b66e1", DueAt: time.Now()}
	if !p.Valid() {
		t.Fatal("valid plan")
	}
	p.DueAt = time.Time{}
	if p.Valid() {
		t.Fatal("deadline required")
	}
}
