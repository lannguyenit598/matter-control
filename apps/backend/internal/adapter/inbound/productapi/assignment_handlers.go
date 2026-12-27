package productapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

type planBody struct {
	Title string    `json:"title"`
	Owner string    `json:"owner"`
	DueAt time.Time `json:"dueAt"`
}

func (p planBody) plan() matter.AssignmentPlan {
	return matter.AssignmentPlan{Title: p.Title, Owner: p.Owner, DueAt: p.DueAt}
}

type factBody struct {
	Text      string `json:"text"`
	Source    string `json:"source"`
	Confirmed bool   `json:"confirmed"`
}
type questionBody struct {
	Text       string `json:"text"`
	Impact     string `json:"impact"`
	Respondent string `json:"respondent"`
}
type neutralBriefBody struct {
	Purpose            string         `json:"purpose"`
	Side               string         `json:"side"`
	Recipient          string         `json:"recipient"`
	TierReason         string         `json:"tierReason"`
	Questions          string         `json:"questions"`
	ReferenceDate      string         `json:"referenceDate"`
	Exclusions         string         `json:"exclusions"`
	Deliverables       string         `json:"deliverables"`
	CompanyPermission  string         `json:"companyPermission"`
	Nda                string         `json:"nda"`
	SuspiciousLocation string         `json:"suspiciousLocation"`
	Neutral            bool           `json:"neutral"`
	Known              []factBody     `json:"known"`
	Missing            []questionBody `json:"missing"`
	Original           string         `json:"original"`
	Main               string         `json:"main"`
	Annexes            []string       `json:"annexes"`
}

func (b neutralBriefBody) brief() matter.NeutralBrief {
	f := matter.BriefFacts{Purpose: b.Purpose, Side: b.Side, Recipient: b.Recipient, TierReason: b.TierReason, Questions: b.Questions, ReferenceDate: b.ReferenceDate, Exclusions: b.Exclusions, Deliverables: b.Deliverables, CompanyPermission: b.CompanyPermission, NDA: b.Nda, SuspiciousLocation: b.SuspiciousLocation, Neutral: b.Neutral}
	for _, k := range b.Known {
		f.Known = append(f.Known, matter.BriefFact{Text: k.Text, Source: k.Source, Confirmed: k.Confirmed})
	}
	for _, q := range b.Missing {
		f.Missing = append(f.Missing, matter.BriefQuestion{Text: q.Text, Impact: q.Impact, Respondent: q.Respondent})
	}
	return matter.NeutralBrief{Facts: f, Original: b.Original, Main: b.Main, Annexes: b.Annexes}
}
func neutralBriefDTO(v matter.NeutralBrief) *neutralBriefBody {
	f := v.Facts
	b := neutralBriefBody{Purpose: f.Purpose, Side: f.Side, Recipient: f.Recipient, TierReason: f.TierReason, Questions: f.Questions, ReferenceDate: f.ReferenceDate, Exclusions: f.Exclusions, Deliverables: f.Deliverables, CompanyPermission: f.CompanyPermission, Nda: f.NDA, SuspiciousLocation: f.SuspiciousLocation, Neutral: f.Neutral, Original: v.Original, Main: v.Main, Annexes: v.Annexes, Known: []factBody{}, Missing: []questionBody{}}
	if b.Annexes == nil {
		b.Annexes = []string{}
	}
	for _, k := range f.Known {
		b.Known = append(b.Known, factBody{k.Text, k.Source, k.Confirmed})
	}
	for _, q := range f.Missing {
		b.Missing = append(b.Missing, questionBody{q.Text, q.Impact, q.Respondent})
	}
	return &b
}

type appointmentBody struct {
	Gate     string `json:"gate"`
	Delegate string `json:"delegate"`
	Reason   string `json:"reason"`
}
type revisionBody struct {
	Check               *checkBody        `json:"check"`
	Dispatch            *dispatchBody     `json:"dispatch"`
	Review              *reviewSummary    `json:"review"`
	Decisions           []decisionBody    `json:"decisions"`
	Issue               *issueBody        `json:"issue"`
	Revision            int64             `json:"revision"`
	Operation           string            `json:"operation"`
	Actor               string            `json:"actor"`
	At                  time.Time         `json:"at"`
	Plan                planBody          `json:"plan"`
	Brief               *neutralBriefBody `json:"brief"`
	Gate                string            `json:"gate"`
	Delegate            string            `json:"delegate"`
	Reason              string            `json:"reason"`
	BriefRevision       int64             `json:"briefRevision"`
	AppointmentRevision int64             `json:"appointmentRevision"`
}
type assignmentBody struct {
	AuthorityCurrent     bool              `json:"authorityCurrent"`
	Review               *reviewSummary    `json:"review"`
	Issues               []issueBody       `json:"issues"`
	ReviewClassification bool              `json:"reviewClassification"`
	ID                   string            `json:"id"`
	IntakeID             string            `json:"intakeId"`
	SplitID              string            `json:"splitId"`
	Revision             int64             `json:"revision"`
	Plan                 planBody          `json:"plan"`
	D1                   string            `json:"d1"`
	D2                   string            `json:"d2"`
	Approved             bool              `json:"approved"`
	Brief                *neutralBriefBody `json:"brief"`
	History              []revisionBody    `json:"history"`
}

func planDTO(p matter.AssignmentPlan) planBody { return planBody{p.Title, p.Owner, p.DueAt} }
func assignmentDTO(a matter.LegalAssignment) assignmentBody {
	out := assignmentBody{ID: a.ID, IntakeID: a.IntakeID, SplitID: a.SplitID, Revision: a.Revision, Plan: planDTO(a.Plan), D1: a.D1.Appointment.Delegate, D2: a.D2.Appointment.Delegate, Approved: a.D1Approved}
	out.AuthorityCurrent = a.AuthorityCurrent
	out.Review = reviewDTO(a.Round)
	issues := a.Issues()
	out.ReviewClassification = matter.SuggestClassification(issues)
	out.Issues = make([]issueBody, 0, len(issues))
	for _, i := range issues {
		out.Issues = append(out.Issues, issueDTO(i, a.IssueBlocked(i)))
	}
	if a.CurrentBrief.Revision != 0 {
		out.Brief = neutralBriefDTO(a.CurrentBrief.Brief)
	}
	for _, r := range a.History {
		v := revisionBody{Check: checkDTO(r.Check), Dispatch: dispatchDTO(r.Dispatch), Review: reviewDTO(r.Review), Revision: r.Revision, Operation: r.Operation, Actor: r.Actor, At: r.At, Plan: planDTO(r.Plan), Gate: r.Appointment.Gate, Delegate: r.Appointment.Delegate, Reason: r.Appointment.Reason, BriefRevision: r.BriefRevision, AppointmentRevision: r.AppointmentRevision}
		for _, d := range r.Decisions.Rows {
			if d.Locations == nil {
				d.Locations = []string{}
			}
			v.Decisions = append(v.Decisions, decisionBody(d))
		}
		if r.Issue.ID != "" {
			i := issueDTO(r.Issue, a.IssueBlocked(r.Issue))
			v.Issue = &i
		}
		if r.Operation == "brief" {
			v.Brief = neutralBriefDTO(r.Brief)
		}
		out.History = append(out.History, v)
	}
	return out
}
func (s *server) pilotEnabled(id string) bool {
	return s.ContractReviewEnabled != nil && s.ContractReviewEnabled(id)
}
func (s *server) assignments(c *echo.Context) ([]matter.LegalAssignment, error) {
	return s.Intakes.ListAssignments(c.Request().Context(), port.ListIntakeQuery{ActorID: actorOf(c), MatterID: c.Param("id")})
}
func (s *server) listAssignments(c *echo.Context) error {
	rows, err := s.assignments(c)
	if err != nil {
		return err
	}
	type item struct {
		assignmentBody
		ETag string `json:"etag"`
	}
	items := make([]item, 0, len(rows))
	for _, a := range rows {
		dto := assignmentDTO(a)
		b, _ := json.Marshal(dto)
		items = append(items, item{dto, etagOf(b)})
	}
	enabled := s.pilotEnabled(c.Param("id"))
	type source struct {
		ID         string `json:"id"`
		DocumentID string `json:"documentId"`
		No         int    `json:"no"`
		Filename   string `json:"filename"`
	}
	sources := []source{}
	if enabled || len(items) > 0 {
		versions, err := s.Intakes.AssignmentSources(c.Request().Context(), port.ListIntakeQuery{ActorID: actorOf(c), MatterID: c.Param("id")})
		if err != nil {
			return err
		}
		for _, v := range versions {
			sources = append(sources, source{v.ID.String(), v.DocumentID.String(), v.No, v.Filename})
		}
	}
	_, err = respond(c, http.StatusOK, map[string]any{"items": items, "enabled": enabled, "sources": sources, "actor": actorOf(c)}, false)
	return err
}
func (s *server) assignment(c *echo.Context) (assignmentBody, error) {
	rows, err := s.assignments(c)
	if err != nil {
		return assignmentBody{}, err
	}
	for _, a := range rows {
		if a.ID == c.Param("assignmentId") {
			return assignmentDTO(a), nil
		}
	}
	return assignmentBody{}, port.ErrNotFound
}
func (s *server) getAssignment(c *echo.Context) error {
	dto, err := s.assignment(c)
	if err != nil {
		return err
	}
	_, err = respond(c, http.StatusOK, dto, true)
	return err
}
func (s *server) changeAssignment(c *echo.Context) error {
	if !s.pilotEnabled(c.Param("id")) {
		return port.ErrNotFound
	}
	cmd := port.AssignmentCmd{ActorID: actorOf(c), MatterID: c.Param("id"), IntakeID: c.Param("intakeId"), AssignmentID: c.Param("assignmentId"), Operation: c.Param("operation")}
	key, err := idempotencyKey(c)
	if err != nil {
		return err
	}
	var raw []byte
	if cmd.IntakeID != "" {
		cmd.Operation = "split"
		var body struct {
			Assignments []planBody `json:"assignments"`
		}
		raw, err = readJSON(c, &body)
		for _, p := range body.Assignments {
			cmd.Assignments = append(cmd.Assignments, p.plan())
		}
		if err == nil {
			cmd.ExpectedRevision, err = s.intakeCAS(c)
		}
	} else {
		switch cmd.Operation {
		case "grant", "revoke":
			var grant reviewGrantBody
			raw, err = readJSON(c, &grant)
			cmd.Reviewer = grant.Reviewer
			cmd.Neutral = grant.Neutral
			cmd.Independent = grant.Independent
			cmd.Reason = grant.Reason
		case "compare":
			var comparison struct {
				Rows []comparisonBody `json:"rows"`
			}
			raw, err = readJSON(c, &comparison)
			for _, v := range comparison.Rows {
				cmd.Comparisons = append(cmd.Comparisons, matter.Comparison(v))
			}
		case "decide":
			var batch struct {
				Rows []decisionBody `json:"rows"`
			}
			raw, err = readJSON(c, &batch)
			for _, v := range batch.Rows {
				cmd.Decisions = append(cmd.Decisions, matter.Decision(v))
			}
		case "inspect":
			var pairs struct {
				Files []pairBody `json:"files"`
			}
			raw, err = readJSON(c, &pairs)
			for _, pair := range pairs.Files {
				cmd.Pairs = append(cmd.Pairs, matter.FilePair(pair))
			}
		case "verify":
			var report reportBody
			raw, err = readJSON(c, &report)
			cmd.Report = report.report()
		case "preflight":
			var pf preflightBody
			raw, err = readJSON(c, &pf)
			cmd.Dispatch = matter.Dispatch{Purpose: pf.Purpose, Recipients: pf.Recipients, Files: pf.Files, Summary: pf.Summary, Visual: pf.Visual, Names: pf.Names, Annexes: pf.Annexes, PersonalReviewed: pf.PersonalReviewed, Manual: pf.Manual}
		case "approve-dispatch":
			var envelope envelopeBody
			raw, err = readJSON(c, &envelope)
			cmd.Dispatch = matter.Dispatch{Purpose: envelope.Purpose, Recipients: envelope.Recipients, Files: envelope.Files}
		case "sent", "discrepancy":
			var sent sendBody
			raw, err = readJSON(c, &sent)
			cmd.Dispatch = matter.Dispatch{Purpose: sent.Purpose, Recipients: sent.Recipients, Files: sent.Files, Channel: sent.Channel, SentAt: sent.SentAt, Reason: sent.Reason}
		case "issue":
			var input issueInput
			raw, err = readJSON(c, &input)
			cmd.Issue = input.issue()
			cmd.IssueID = input.ID
		case "confirm-source":
			var input struct {
				ID string `json:"id"`
			}
			raw, err = readJSON(c, &input)
			cmd.IssueID = input.ID
		case "answer":
			var input struct {
				ID     string `json:"id"`
				Answer string `json:"answer"`
			}
			raw, err = readJSON(c, &input)
			cmd.IssueID = input.ID
			cmd.Answer = input.Answer
		case "plan":
			var p planBody
			raw, err = readJSON(c, &p)
			cmd.Plan = p.plan()
		case "brief":
			var b neutralBriefBody
			raw, err = readJSON(c, &b)
			cmd.Brief = b.brief()
		case "appoint":
			var a appointmentBody
			raw, err = readJSON(c, &a)
			cmd.Gate, cmd.Delegate, cmd.Reason = a.Gate, a.Delegate, a.Reason
		case "approve":
			raw, err = readJSON(c, &struct{}{})
		default:
			return port.ErrNotFound
		}
		if err == nil {
			cmd.ExpectedRevision, err = expectedRevision(c.Request().Header.Get("If-Match"), func() ([]byte, int64, error) {
				a, err := s.assignment(c)
				if err != nil {
					return nil, 0, err
				}
				b, err := json.Marshal(a)
				return b, a.Revision, err
			})
		}
	}
	if err != nil {
		return err
	}
	cmd.IdempotencyKey = key
	cmd.RequestHash = s.fp(c, raw)
	out, err := s.Intakes.ChangeAssignment(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	markReplay(c, out.Replayed)
	_, err = respond(c, http.StatusCreated, createdBody{ID: out.ID, Kind: out.Kind, Seq: out.Seq}, false)
	return err
}
