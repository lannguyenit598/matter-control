package mattercontrol

import (
	"archive/zip"
	"bytes"
	"testing"
	"time"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
	"leonx.me/matter-control/internal/core/service"
)

func assignmentContract(t *testing.T, newBundle Factory) {
	e := newW2Env(t, newBundle)
	ctx := e.ctx
	var objects port.ObjectStore = e.objs
	if e.b.Objects != nil {
		objects = e.b.Objects
	}
	s := service.NewContractIntakes(e.work, objects)
	actor, m := e.owner.String(), e.m.String()
	source := port.CreateIntakeCmd{ActorID: actor, MatterID: m, IdempotencyKey: newKey(), RequestHash: anyHash, Title: "Lease", ReceivedAt: time.Now().Add(-time.Hour)}
	doc := e.document("Lease")
	version := func(text string) string {
		t.Helper()
		var raw bytes.Buffer
		w := zip.NewWriter(&raw)
		part, err := w.Create("word/document.xml")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write([]byte("<document><body><p>" + text + "</p></body></document>")); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		ref, err := objects.Put(ctx, e.m, &raw, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		res, err := e.ev.AddVersion(ctx, port.AddVersionCmd{ActorID: e.editor.String(), MatterID: m, DocumentID: doc.Document.ID.String(), IdempotencyKey: newKey(), RequestHash: anyHash, Filename: "lease.docx", MediaType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Ref: ref})
		if err != nil {
			t.Fatal(err)
		}
		return res.ID
	}
	v := version("<t>Signing</t>")
	source.Attachments = []string{v}
	r, err := s.CreateIntake(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	source.Attachments = []string{newKey()}
	source.IdempotencyKey = newKey()
	if _, err = s.CreateIntake(ctx, source); err == nil {
		t.Fatal("unknown file accepted")
	}
	day := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	cmd := port.AssignmentCmd{ActorID: actor, MatterID: m, IntakeID: r.ID, IdempotencyKey: newKey(), RequestHash: anyHash, ExpectedRevision: 1, Operation: "split", Assignments: []matter.AssignmentPlan{{Title: "Lease", Owner: actor, DueAt: day}, {Title: "Tax", Owner: e.out.String(), DueAt: day.Add(time.Hour)}}}
	if _, err = s.ChangeAssignment(ctx, cmd); err == nil {
		t.Fatal("foreign owner accepted")
	}
	q := port.ListIntakeQuery{ActorID: actor, MatterID: m}
	list, err := s.ListAssignments(ctx, q)
	if err != nil || len(list) != 0 {
		t.Fatal("partial split", err)
	}
	cmd.Assignments[1].Owner = e.editor.String()
	res, err := s.ChangeAssignment(ctx, cmd)
	if err != nil {
		t.Fatal(err)
	}
	list, err = s.ListAssignments(ctx, q)
	if err != nil || len(list) != 2 {
		t.Fatal("split", err)
	}
	first := list[0]
	update := port.AssignmentCmd{ActorID: actor, MatterID: m, AssignmentID: first.ID, IdempotencyKey: newKey(), RequestHash: anyHash, ExpectedRevision: 1, Operation: "plan", Plan: first.Plan}
	update.Plan.DueAt = day.Add(2 * time.Hour)
	if _, err = s.ChangeAssignment(ctx, update); err != nil {
		t.Fatal(err)
	}
	update.IdempotencyKey = newKey()
	if _, err = s.ChangeAssignment(ctx, update); err == nil {
		t.Fatal("lost update")
	}
	after, err := s.ListAssignments(ctx, q)
	if err != nil || after[1].Plan != list[1].Plan || !after[0].Plan.DueAt.Equal(update.Plan.DueAt) {
		t.Fatal("unrelated plan changed", err)
	}
	apply := func(c port.AssignmentCmd) matter.LegalAssignment {
		t.Helper()
		c.ActorID = actor
		c.MatterID = m
		c.AssignmentID = first.ID
		c.IdempotencyKey = newKey()
		c.RequestHash = anyHash
		c.ExpectedRevision = after[0].Revision
		if _, err := s.ChangeAssignment(ctx, c); err != nil {
			t.Fatal(c.Operation, err)
		}
		after, err = s.ListAssignments(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return after[0]
	}
	apply(port.AssignmentCmd{Operation: "appoint", Gate: "D1", Delegate: actor, Reason: "Lead"})
	brief := matter.NeutralBrief{Original: v, Main: v, Facts: matter.BriefFacts{Purpose: "Review", Side: "Tenant", Recipient: "Client", TierReason: "Standard", Questions: "Rent", ReferenceDate: "2026-01-01", Exclusions: "Tax", Deliverables: "Review on Friday", CompanyPermission: "UNKNOWN", NDA: "UNKNOWN", Neutral: true, Known: []matter.BriefFact{{Text: "Lease", Source: "Intake", Confirmed: true}}}}
	apply(port.AssignmentCmd{Operation: "brief", Brief: brief})
	if !apply(port.AssignmentCmd{Operation: "approve"}).D1Approved {
		t.Fatal("D1 round trip")
	}
	issue := matter.ContractIssue{Class: "B", Number: "2.1", Cluster: "Rent", Step: "Pay", Evidence: "Receipt", Consequence: "Earlier", Treatment: "Revise", Question: "Accept?", CommercialReason: "Business", Locations: []matter.IssueLocation{{Version: v, Reference: "clause 5"}, {MissingOwner: actor, Reference: "annex 2"}}, Escalation: matter.IssueQuestion{Number: "2.1a", Kind: "MANAGEMENT", Text: "Raise?", DueDate: "2027-01-01", Recipient: "Client", Impact: "Rent"}}
	i := apply(port.AssignmentCmd{Operation: "issue", Issue: issue}).Issue
	if i.ID == "" || len(i.Locations) != 2 || !i.Blocked() {
		t.Fatal("missing annex")
	}
	answered := apply(port.AssignmentCmd{Operation: "answer", IssueID: i.ID, Answer: "Yes"}).Issue
	if answered.Escalation.AnsweredBy != actor || !answered.Blocked() {
		t.Fatal("missing annex still blocks")
	}
	issue.Locations = issue.Locations[:1]
	issue.Escalation = matter.IssueQuestion{}
	fixed := apply(port.AssignmentCmd{Operation: "issue", IssueID: i.ID, Issue: issue}).Issue
	w1 := w1Env{t: t, ws: e.ws, ctx: e.ctx}
	if err := w1.grantWS(e.owner, e.wsID, e.out, "MEMBER", w1.wsRevision(e.owner, e.wsID)); err != nil {
		t.Fatal(err)
	}
	granted := apply(port.AssignmentCmd{Operation: "grant", Reviewer: e.out.String(), Independent: true, Neutral: true, Reason: "Independent review"})
	pkg, err := e.ev.ReadPackage(ctx, e.out.String(), granted.Round.ID)
	if err != nil || len(pkg.Inputs.Files) != 1 {
		t.Fatal("grant", err)
	}
	_, err = e.ev.SubmitPackage(ctx, port.ReviewSubmission{ActorID: e.out.String(), PackageID: pkg.ID, Operation: "submit", ExpectedRevision: pkg.Revision, Independent: true, Findings: []matter.Finding{{Location: "Clause 5", Position: "Check rent", Reason: "Handover"}}, IdempotencyKey: newKey(), RequestHash: anyHash})
	if err != nil {
		t.Fatal("submit", err)
	}
	if _, err = e.ev.ReadPackage(ctx, e.out.String(), pkg.ID); err == nil {
		t.Fatal("submission did not close")
	}
	after, err = s.ListAssignments(ctx, q)
	if err != nil || len(after[0].Round.Findings) != 1 {
		t.Fatal("missing findings", err)
	}
	apply(port.AssignmentCmd{Operation: "compare", Comparisons: []matter.Comparison{{Kind: "AGREE", IssueID: i.ID, Finding: 1, Reason: "Same concern"}}})
	apply(port.AssignmentCmd{Operation: "appoint", Gate: "D2", Delegate: actor, Reason: "Commercial lead"})
	batch := apply(port.AssignmentCmd{Operation: "decide", Decisions: []matter.Decision{{IssueID: i.ID, IssueRevision: fixed.Revision, Choice: "REVISE", Terms: "Handover", Alternatives: "Signing", Conditions: "None", Locations: []string{"clause 5"}, Reason: "Rent"}}})
	if batch.CurrentDecisions()[i.ID].Choice != "REVISE" {
		t.Fatal("missing D2 decision")
	}
	next := version("<del><delText>Signing</delText></del><ins><t>Handover</t></ins>")
	inspection := apply(port.AssignmentCmd{Operation: "inspect", Pairs: []matter.FilePair{{Before: v, After: next, Editor: e.editor.String()}}})
	if !inspection.Check.Files[0].Tracked || len(inspection.Check.Files[0].Differences) != 1 {
		t.Fatalf("inspection: %+v", inspection.Check.Files)
	}
	report := matter.CheckReport{Rendered: true, Locations: []matter.CheckedLocation{{IssueID: i.ID, Version: v, Reference: "clause 5", Passed: true}}, Changes: []matter.ChangeLink{{File: next, Paragraph: "word/document.xml#1", IssueID: i.ID}}}
	deny := func(op, who string, dispatch matter.Dispatch) {
		t.Helper()
		if _, err := s.ChangeAssignment(ctx, port.AssignmentCmd{ActorID: who, MatterID: m, AssignmentID: first.ID, ExpectedRevision: after[0].Revision, Operation: op, Report: report, Dispatch: dispatch, IdempotencyKey: newKey(), RequestHash: anyHash}); err == nil {
			t.Fatal("unexpected success", op)
		}
	}
	deny("verify", e.editor.String(), matter.Dispatch{})
	if !apply(port.AssignmentCmd{Operation: "verify", Report: report}).Check.Passed {
		t.Fatal("check failed")
	}
	d := matter.Dispatch{Recipients: []string{"b@example.test"}, Purpose: "Negotiation", Summary: "Rent starts on handover", Files: []string{next}, Names: true, Visual: true, Annexes: true}
	if !apply(port.AssignmentCmd{Operation: "preflight", Dispatch: d}).Dispatch.EligibleForApproval {
		t.Fatal("preflight")
	}
	deny("approve-dispatch", e.editor.String(), d)
	approval := apply(port.AssignmentCmd{Operation: "approve-dispatch", Dispatch: matter.Dispatch{Recipients: d.Recipients, Files: d.Files, Purpose: d.Purpose}})
	sent := matter.Dispatch{Purpose: d.Purpose, Recipients: []string{"c@example.test"}, Files: d.Files, Channel: "Email", SentAt: approval.At, Reason: "Synthetic message"}
	deny("sent", actor, sent)
	sent.Recipients = d.Recipients
	result := apply(port.AssignmentCmd{Operation: "sent", Dispatch: sent})
	if result.Dispatch.ApprovalRevision != approval.Revision || result.Dispatch.Channel != "Email" {
		t.Fatal("missing D3 link or channel")
	}
	deny("sent", actor, sent)
	again, err := s.ChangeAssignment(ctx, cmd)
	if err != nil || !again.Replayed || again.ID != res.ID {
		t.Fatal("lost receipt", err)
	}
	if _, _, _, err = s.ConvertIntake(ctx, port.ConvertIntakeCmd{ActorID: actor, MatterID: m, IntakeID: r.ID, Kind: "ACTION", Title: "Second", Outcome: "done", IdempotencyKey: newKey(), RequestHash: anyHash}); err == nil {
		t.Fatal("converted twice")
	}
}

func raceAssignment(t *testing.T, newBundle Factory) {
	e := newW2Env(t, newBundle)
	s := service.NewIntakeService(e.work)
	actor, m := e.owner.String(), e.m.String()
	source, err := s.CreateIntake(e.ctx, port.CreateIntakeCmd{ActorID: actor, MatterID: m, IdempotencyKey: newKey(), RequestHash: anyHash, Title: "Only once", ReceivedAt: time.Now().Add(-time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	split, convert := make(chan error, 1), make(chan error, 1)
	go func() {
		<-start
		_, err := s.ChangeAssignment(e.ctx, port.AssignmentCmd{ActorID: actor, MatterID: m, IntakeID: source.ID, IdempotencyKey: newKey(), RequestHash: anyHash, ExpectedRevision: 1, Operation: "split", Assignments: []matter.AssignmentPlan{{Title: "Lease", Owner: actor, DueAt: time.Now().Add(time.Hour)}}})
		split <- err
	}()
	go func() {
		<-start
		_, _, _, err := s.ConvertIntake(e.ctx, port.ConvertIntakeCmd{ActorID: actor, MatterID: m, IntakeID: source.ID, IdempotencyKey: newKey(), RequestHash: anyHash, Kind: "ACTION", Title: "Ordinary", Outcome: "Reviewed"})
		convert <- err
	}()
	close(start)
	a, b := <-split, <-convert
	if (a == nil) == (b == nil) {
		t.Fatalf("must commit exactly one disposition: %v %v", a, b)
	}
	list, err := s.ListAssignments(e.ctx, port.ListIntakeQuery{ActorID: actor, MatterID: m})
	if err != nil || (len(list) == 1) != (a == nil) {
		t.Fatal("partial split", err)
	}
	r, err := s.GetIntake(e.ctx, port.GetIntakeQuery{ActorID: actor, MatterID: m, IntakeID: source.ID})
	if err != nil || r.Status != matter.IntakeConverted || (r.ItemID != nil) != (b == nil) {
		t.Fatal("inconsistent conversion", err)
	}
}
